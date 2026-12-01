package tempest

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/amatsagu/tempest/v2/discord"
	"github.com/amatsagu/tempest/v2/rest"
)

type failingWriter struct{}

func (failingWriter) Header() http.Header { return http.Header{} }
func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}
func (failingWriter) WriteHeader(int) {}

type failingCloseBody struct {
	io.Reader
}

func (failingCloseBody) Close() error { return errors.New("close failed") }

func TestClientHTTPErrorHooksAndPanicRecovery(t *testing.T) {
	t.Parallel()

	var (
		cmdErrSeen   atomic.Pointer[error]
		cmpErrSeen   atomic.Pointer[error]
		modalErrSeen atomic.Pointer[error]
	)

	client, priv := newTestClientPair(t, ClientHooks{
		CommandError: func(ctx context.Context, cmd Command, itx *CommandInteraction, err error) {
			cmdErrSeen.Store(&err)
		},
		ComponentError: func(ctx context.Context, itx *ComponentInteraction, err error) {
			cmpErrSeen.Store(&err)
		},
		ModalError: func(ctx context.Context, itx *ModalInteraction, err error) {
			modalErrSeen.Store(&err)
		},
	})

	if err := client.RegisterCommand(Command{
		Name: "errcmd", Description: "Err cmd",
		SlashCommandHandler: func(ctx context.Context, itx *CommandInteraction) error {
			if err := itx.SendLinearReply(ctx, "ok", true); err != nil {
				return err
			}
			return errors.New("cmd boom")
		},
	}); err != nil {
		t.Fatal(err)
	}

	if err := client.RegisterComponent("cmp:{id}", func(ctx context.Context, itx *ComponentInteraction) error {
		if itx.PathValue("id") == "fail" {
			return errors.New("cmp boom")
		}
		return itx.AcknowledgeWithLinearUpdate(ctx, "cmp ok")
	}); err != nil {
		t.Fatal(err)
	}

	if err := client.RegisterModal("mdl:{id}", func(ctx context.Context, itx *ModalInteraction) error {
		panic("modal panic")
	}); err != nil {
		t.Fatal(err)
	}

	recCmd := httptest.NewRecorder()
	cmdPayload := `{"id":"100","application_id":"123456789012345678","type":2,"token":"http-tok","app_permissions":"0","data":{"id":"2","name":"errcmd","type":1}}`
	client.ServeHTTP(recCmd, signedInteractionRequest(t, priv, cmdPayload))
	if recCmd.Code != http.StatusOK || !strings.Contains(recCmd.Body.String(), "ok") {
		t.Fatalf("errcmd status = (%d, %s), want 200 ok", recCmd.Code, recCmd.Body.String())
	}
	if errPtr := cmdErrSeen.Load(); errPtr == nil || !strings.Contains((*errPtr).Error(), "cmd boom") {
		t.Fatalf("expected CommandError hook with cmd boom, got %v", errPtr)
	}

	recCmp := httptest.NewRecorder()
	cmpPayload := `{"id":"101","application_id":"123456789012345678","type":3,"token":"http-tok","app_permissions":"0","data":{"custom_id":"cmp:fail","component_type":2}}`
	client.ServeHTTP(recCmp, signedInteractionRequest(t, priv, cmpPayload))
	if recCmp.Code != http.StatusNoContent {
		t.Fatalf("cmp status = %d, want 204", recCmp.Code)
	}
	if errPtr := cmpErrSeen.Load(); errPtr == nil || !strings.Contains((*errPtr).Error(), "cmp boom") {
		t.Fatalf("expected ComponentError hook with cmp boom, got %v", errPtr)
	}

	recMdl := httptest.NewRecorder()
	mdlPayload := `{"id":"102","application_id":"123456789012345678","type":5,"token":"http-tok","app_permissions":"0","data":{"custom_id":"mdl:99","components":[]}}`
	client.ServeHTTP(recMdl, signedInteractionRequest(t, priv, mdlPayload))
	if recMdl.Code != http.StatusNoContent {
		t.Fatalf("mdl status = %d, want 204", recMdl.Code)
	}
	if errPtr := modalErrSeen.Load(); errPtr == nil || !strings.Contains((*errPtr).Error(), "handler panic") {
		t.Fatalf("expected ModalError hook on recovered panic, got %v", errPtr)
	}
}

func TestClientDecoupledContextAndShutdown(t *testing.T) {
	t.Parallel()

	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	client := NewClient(ClientConfig{
		Token:                 testBotToken("123456789012345678"),
		PublicKey:             hex.EncodeToString(pub),
		MaxConcurrentHandlers: 2,
		AckTimeout:            500 * time.Millisecond,
	})

	continuedAfterHTTP := make(chan bool, 1)
	if err := client.RegisterCommand(Command{
		Name: "async", Description: "Defer and continue",
		SlashCommandHandler: func(ctx context.Context, itx *CommandInteraction) error {
			if err := itx.Defer(ctx, true); err != nil {
				return err
			}
			time.Sleep(30 * time.Millisecond)
			continuedAfterHTTP <- ctx.Err() == nil
			return nil
		},
	}); err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	body := `{"id":"1","application_id":"123456789012345678","type":2,"token":"tok","app_permissions":"0","data":{"id":"2","name":"async","type":1}}`
	client.ServeHTTP(rec, signedInteractionRequest(t, priv, body))

	var resp discord.ResponseMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Type != discord.DeferredChannelMessageWithSourceResponseType {
		t.Fatalf("response type = %d, want defer", resp.Type)
	}

	if ok := <-continuedAfterHTTP; !ok {
		t.Fatal("handler ctx was canceled when ServeHTTP returned after Defer")
	}

	if err := client.Shutdown(t.Context()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	// Rejects new interactions after Shutdown.
	rec2 := httptest.NewRecorder()
	client.ServeHTTP(rec2, signedInteractionRequest(t, priv, `{"type":1}`))
	if rec2.Code != http.StatusServiceUnavailable {
		t.Fatalf("status after Shutdown = %d, want 503", rec2.Code)
	}
}

func TestClientEdgeBranches(t *testing.T) {
	t.Parallel()

	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	pubHex := hex.EncodeToString(pub)

	t.Run("ShutdownTimeout", func(t *testing.T) {
		c := NewClient(ClientConfig{
			Token:      testBotToken("123456789012345678"),
			PublicKey:  pubHex,
			AckTimeout: 20 * time.Millisecond,
		})

		unblock := make(chan struct{})
		started := make(chan struct{})
		_ = c.RegisterCommand(Command{
			Name: "block", Description: "Block",
			SlashCommandHandler: func(ctx context.Context, itx *CommandInteraction) error {
				close(started)
				<-unblock
				return nil
			},
		})

		go func() {
			rec := httptest.NewRecorder()
			c.ServeHTTP(rec, signedInteractionRequest(t, priv, `{"id":"1","application_id":"123456789012345678","type":2,"token":"t","app_permissions":"0","data":{"id":"2","name":"block","type":1}}`))
		}()
		<-started

		shortCtx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
		defer cancel()
		if err := c.Shutdown(shortCtx); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Shutdown(short) = %v, want DeadlineExceeded", err)
		}

		close(unblock)
		if err := c.Shutdown(context.Background()); err != nil {
			t.Fatalf("Shutdown(background) after handler exit = %v", err)
		}
	})

	t.Run("RESTHelperErrors", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"message":"bad","code":50001}`))
		}))
		defer srv.Close()

		c := NewClient(ClientConfig{
			Token:     testBotToken("123456789012345678"),
			PublicKey: pubHex,
			Rest: rest.NewRestClient(rest.RestClientConfig{
				Token:      testBotToken("123456789012345678"),
				BaseURL:    srv.URL,
				MaxRetries: 1,
			}),
		})
		defer func() { _ = c.Shutdown(t.Context()) }()

		ctx := t.Context()
		chID := discord.ChannelID{Snowflake: 1}
		uID := discord.UserID{Snowflake: 2}
		gID := discord.GuildID{Snowflake: 3}
		eID := discord.EntitlementID{Snowflake: 4}

		if _, err := c.SendLinearMessage(ctx, chID, "hi"); err == nil {
			t.Error("expected SendLinearMessage error")
		}
		if _, err := c.SendPrivateMessage(ctx, uID, discord.Message{Content: "hi"}, nil); err == nil {
			t.Error("expected SendPrivateMessage error")
		}
		if _, err := c.FetchUser(ctx, uID); err == nil {
			t.Error("expected FetchUser error")
		}
		if _, err := c.FetchMember(ctx, gID, uID); err == nil {
			t.Error("expected FetchMember error")
		}
		if _, err := c.FetchEntitlementsPage(ctx, "?exclude_ended=true"); err == nil {
			t.Error("expected FetchEntitlementsPage(?...) error")
		}
		if _, err := c.FetchEntitlement(ctx, eID); err == nil {
			t.Error("expected FetchEntitlement error")
		}

		_ = c.RegisterCommand(Command{Name: "a", Description: "a"})
		if err := c.SyncCommands(ctx, nil, nil, false); err == nil {
			t.Error("expected global SyncCommands error")
		}
		if err := c.SyncCommands(ctx, []discord.GuildID{gID}, nil, false); err == nil {
			t.Error("expected guild SyncCommands error")
		}
	})

	t.Run("FindInteractiveComponentTopAndMiss", func(t *testing.T) {
		rowChildren := []discord.ActionRowChildComponent{
			discord.ButtonComponent{Type: discord.ButtonComponentType, CustomID: "top-btn"},
		}
		if b, ok := FindInteractiveComponent(rowChildren, func(b discord.ButtonComponent) bool { return b.CustomID == "top-btn" }); !ok || b.CustomID != "top-btn" {
			t.Fatalf("expected top-btn match, got (%+v, %t)", b, ok)
		}

		tree := []discord.MessageComponent{
			discord.ActionRowComponent{
				Type:       discord.ActionRowComponentType,
				Components: []discord.ActionRowChildComponent{discord.ButtonComponent{Type: discord.ButtonComponentType, CustomID: "row-btn"}},
			},
			discord.SectionComponent{
				Type:      discord.SectionComponentType,
				Accessory: nil,
			},
			discord.ContainerComponent{
				Type: discord.ContainerComponentType,
				Components: []discord.ContainerChildComponent{
					discord.TextDisplayComponent{Type: discord.TextDisplayComponentType, Content: "hi"},
				},
			},
		}

		if _, ok := FindInteractiveComponent(tree, func(b discord.ButtonComponent) bool { return b.CustomID == "missing" }); ok {
			t.Fatal("expected miss on missing button")
		}
	})

	t.Run("NilPoolsAndSessionEdgeCases", func(t *testing.T) {
		var zeroClient Client
		zeroClient.tracef("ignored %d", 1)

		timer := zeroClient.acquireTimer(10 * time.Millisecond)
		zeroClient.releaseTimer(timer)

		lr := zeroClient.acquireLimitedReader(strings.NewReader("abc"), 2)
		zeroClient.releaseLimitedReader(lr)

		buf := zeroClient.acquireBuffer()
		buf.Grow(maxPooledBodyBufferCap + 1024)
		zeroClient.releaseBuffer(nil)
		zeroClient.releaseBuffer(buf)

		if err := (&interactionContext{}).respondStatic(t.Context(), bodyPingResponse); err == nil {
			t.Fatal("expected error with nil Client")
		}

		c, priv2 := newTestClientPair(t, ClientHooks{})
		ic := interactionContext{Client: c, session: c.acquireSession()}
		canceledCtx, cancel := context.WithCancel(t.Context())
		cancel()
		if err := ic.respondStatic(canceledCtx, bodyPingResponse); !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled respondStatic = %v, want Canceled", err)
		}
		if err := ic.respondJSON(canceledCtx, &discord.ResponseMessage{}); !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled respondJSON = %v, want Canceled", err)
		}
		ic.session.releaseRef()
		ic.session.releaseRef()

		bigBuf := c.acquireBuffer()
		bigBuf.Grow(maxPooledBodyBufferCap + 4096)
		c.releaseBuffer(bigBuf)

		s := c.acquireSession()
		s.tryRespond([]byte("stale"), c.acquireBuffer())
		s.releaseRef()
		s.releaseRef()

		reused := c.acquireSession()
		reused.finishEmpty()
		reused.releaseRef()
		reused.releaseRef()

		type baseKey struct{}
		c.baseCtx = context.WithValue(c.baseCtx, baseKey{}, "base-v")
		type reqKey struct{}
		rCtx := context.WithValue(t.Context(), reqKey{}, "req-v")

		s2 := c.acquireSession()
		hCtx, hCancel, stop := c.interactionContext(rCtx, s2)
		if hCtx.Value(baseKey{}) != "base-v" || hCtx.Value(reqKey{}) != "req-v" {
			t.Fatalf("mergedValueCtx values failed: %v %v", hCtx.Value(baseKey{}), hCtx.Value(reqKey{}))
		}
		if s2.hasResponded() {
			t.Fatal("expected hasResponded false initially")
		}
		if stop != nil {
			stop()
		}
		hCancel()
		s2.releaseRef()
		s2.releaseRef()

		req := httptest.NewRequest(http.MethodPost, "/", failingCloseBody{Reader: strings.NewReader(`{"type":1}`)})
		msg := append([]byte("1700"), `{"type":1}`...)
		req.Header.Set("X-Signature-Ed25519", hex.EncodeToString(ed25519.Sign(priv2, msg)))
		req.Header.Set("X-Signature-Timestamp", "1700")
		if _, bodyBuf, ok := c.verifyRequest(req, c.PublicKey, 1024); !ok {
			t.Fatal("expected verifyRequest to succeed even if Close errors")
		} else {
			c.releaseBuffer(bodyBuf)
		}

		var dst [4]byte
		if decodeHex(dst[:], "ab") {
			t.Fatal("expected decodeHex short input false")
		}
		if decodeHex(dst[:], "abcz0000") {
			t.Fatal("expected decodeHex bad low nibble false")
		}

		c.writeJSON(failingWriter{}, []byte(`{"ok":true}`))

		for _, raw := range []string{`{"a":`, `{"a":1`, `{"type":1e999}`, `{"nested":{"type":"x"},"list":[1,"a\"b",2]}`, `{"t\"ype":2}`} {
			if _, err := peekInteractionType([]byte(raw)); err == nil {
				t.Errorf("expected peekInteractionType(%q) error", raw)
			}
		}
		if got, err := peekInteractionType([]byte(`{"meta":{"escaped":"\"inner"},"tags":["x",{"k":1}],"\u0074ype":2}`)); err != nil || got != discord.ApplicationCommandInteractionType {
			t.Fatalf("escaped peekInteractionType = (%d, %v), want 2", got, err)
		}
	})

	t.Run("AlreadyRespondedAndDeferEdgeCases", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)
			if strings.HasSuffix(r.URL.Path, "/fail-tok") {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		}))
		defer srv.Close()

		c, priv2 := newTestClientPair(t, ClientHooks{})
		c.Rest = rest.NewRestClient(rest.RestClientConfig{
			Token:      testBotToken("123456789012345678"),
			BaseURL:    srv.URL,
			MaxRetries: 1,
		})

		_ = c.RegisterCommand(Command{
			Name: "nil-handler", Description: "nil",
		})
		if err := c.dispatchCommand(t.Context(), &CommandInteraction{
			Client: c,
			ID:     1, ApplicationID: discord.AppID{Snowflake: 123456789012345678}, Token: "t",
			Data: discord.CommandInteractionData{Name: "nil-handler"},
		}); err == nil {
			t.Fatal("expected error for nil SlashCommandHandler")
		}

		for _, payload := range []string{
			`not-json`,
			`{"type":2,"data":123}`,
			`{"type":3,"data":123}`,
			`{"type":4,"data":123}`,
			`{"type":5,"data":123}`,
		} {
			recBad := httptest.NewRecorder()
			c.ServeHTTP(recBad, signedInteractionRequest(t, priv2, payload))
			if recBad.Code != http.StatusBadRequest {
				t.Errorf("ServeHTTP(%q) status = %d, want 400", payload, recBad.Code)
			}
		}

		doubleDone := make(chan error, 1)
		_ = c.RegisterCommand(Command{
			Name: "double", Description: "double",
			SlashCommandHandler: func(ctx context.Context, itx *CommandInteraction) error {
				if err := itx.Defer(ctx, true); err != nil {
					doubleDone <- err
					return err
				}
				if !errors.Is(itx.Defer(ctx, true), ErrAlreadyDeferred) {
					err := errors.New("expected ErrAlreadyDeferred on second Defer")
					doubleDone <- err
					return err
				}
				if err := itx.SendLinearReply(ctx, "ok", false); err != nil {
					doubleDone <- err
					return err
				}
				if !errors.Is(itx.SendLinearReply(ctx, "again", false), ErrAlreadyResponded) {
					err := errors.New("expected ErrAlreadyResponded on second SendReply")
					doubleDone <- err
					return err
				}
				doubleDone <- nil
				return nil
			},
		})
		recDouble := httptest.NewRecorder()
		c.ServeHTTP(recDouble, signedInteractionRequest(t, priv2, `{"id":"1","application_id":"123456789012345678","type":2,"token":"ok-tok","app_permissions":"0","data":{"id":"2","name":"double","type":1}}`))
		if recDouble.Code != http.StatusOK {
			t.Fatalf("double status = %d", recDouble.Code)
		}
		if err := <-doubleDone; err != nil {
			t.Fatalf("double command = %v", err)
		}

		itxCmd := &CommandInteraction{
			Client: c,
			ID:     1, ApplicationID: discord.AppID{Snowflake: 1}, Token: "fail-tok",
		}
		if _, err := itxCmd.SendLinearFollowUp(t.Context(), "fail", true); err == nil {
			t.Fatal("expected SendLinearFollowUp error on 500 server")
		}

		itxCmp := &ComponentInteraction{
			Client: c, responded: true,
		}
		if !errors.Is(itxCmp.AcknowledgeWithLinearMessage(t.Context(), "x", true), ErrAlreadyResponded) {
			t.Fatal("expected ErrAlreadyResponded on ComponentInteraction.AcknowledgeWithLinearMessage")
		}
		if !errors.Is(itxCmp.AcknowledgeWithLinearUpdate(t.Context(), "x"), ErrAlreadyResponded) {
			t.Fatal("expected ErrAlreadyResponded on ComponentInteraction.AcknowledgeWithLinearUpdate")
		}
		if !errors.Is(itxCmp.Defer(t.Context(), true), ErrAlreadyDeferred) {
			t.Fatal("expected ErrAlreadyDeferred on ComponentInteraction.Defer")
		}
		if !errors.Is(itxCmp.AcknowledgeWithModal(t.Context(), discord.ResponseModalData{CustomID: "m", Title: "t"}), ErrAlreadyDeferred) {
			t.Fatal("expected ErrAlreadyDeferred on ComponentInteraction.AcknowledgeWithModal")
		}

		itxMdl := &ModalInteraction{
			Client: c, responded: true,
		}
		if !errors.Is(itxMdl.Defer(t.Context(), true), ErrAlreadyDeferred) {
			t.Fatal("expected ErrAlreadyDeferred on ModalInteraction.Defer")
		}
		if !errors.Is(itxMdl.AcknowledgeWithLinearMessage(t.Context(), "x", true), ErrAlreadyResponded) {
			t.Fatal("expected ErrAlreadyResponded on ModalInteraction.AcknowledgeWithLinearMessage")
		}
		if !errors.Is(itxMdl.AcknowledgeWithLinearUpdate(t.Context(), "x"), ErrAlreadyResponded) {
			t.Fatal("expected ErrAlreadyResponded on ModalInteraction.AcknowledgeWithLinearUpdate")
		}

		_ = c.RegisterCommand(Command{
			Name: "acfail", Description: "acfail",
			AutoCompleteHandler: func(ctx context.Context, itx *CommandInteraction) ([]discord.CommandOptionChoice, error) {
				panic(errors.New("err panic"))
			},
		})
		recAC := httptest.NewRecorder()
		c.ServeHTTP(recAC, signedInteractionRequest(t, priv2, `{"id":"1","application_id":"123456789012345678","type":4,"token":"t","app_permissions":"0","data":{"id":"2","name":"acfail","type":1}}`))
		if recAC.Code != http.StatusInternalServerError {
			t.Fatalf("autocomplete panic status = %d, want 500", recAC.Code)
		}

		pr := newPatternRouter[string]()
		_ = pr.register("a:{x}", "1")
		_ = pr.register("aa:{x}", "2")
		_ = pr.register("b:{x}:{y}", "3")
		_ = pr.register("ab:{x}", "4")
		_ = pr.register("ab:{x}", "dup")
		if pr.unregister("") || pr.unregister("{missing}") {
			t.Fatal("expected empty/missing unregister false")
		}
		for range pr.all() {
			break
		}
		for range c.RegisteredCommands() {
			break
		}

		// Exercise >128-byte subcommand lookup fallback paths cleanly.
		longRoot := strings.Repeat("r", 70)
		longGroup := strings.Repeat("g", 40)
		longSub := strings.Repeat("s", 70)
		_ = c.RegisterCommand(Command{Name: longRoot, Description: "long"})
		_ = c.RegisterSubCommand(Command{
			Name: longSub, Description: "long sub",
			SlashCommandHandler: func(ctx context.Context, itx *CommandInteraction) error { return nil },
		}, longRoot)
		_ = c.RegisterSubCommand(Command{
			Name: longSub, Description: "long grouped sub",
			SlashCommandHandler: func(ctx context.Context, itx *CommandInteraction) error { return nil },
		}, longRoot, longGroup)
		if _, ok := c.lookupSubCommand(longRoot, longSub); !ok {
			t.Fatal("expected long lookupSubCommand match")
		}
		if _, ok := c.lookupGroupedSubCommand(longRoot, longGroup, longSub); !ok {
			t.Fatal("expected long lookupGroupedSubCommand match")
		}
	})
}

func TestClientCommandPermissionsAndHooks(t *testing.T) {
	t.Parallel()

	t.Run("DedicatedHooksOrderAdminAndSubcommandIndependence", func(t *testing.T) {
		var (
			userHookCalled atomic.Bool
			botHookCalled  atomic.Bool
			preCmdCalled   atomic.Bool
			lastMissingUsr atomic.Uint64
			lastMissingBot atomic.Uint64
		)

		client, priv := newTestClientPair(t, ClientHooks{
			MissingUserPermissions: func(ctx context.Context, cmd Command, itx *CommandInteraction, missing discord.PermissionFlags) {
				userHookCalled.Store(true)
				lastMissingUsr.Store(uint64(missing))
				_ = itx.SendLinearReply(ctx, "missing user perms", true)
			},
			MissingBotPermissions: func(ctx context.Context, cmd Command, itx *CommandInteraction, missing discord.PermissionFlags) {
				botHookCalled.Store(true)
				lastMissingBot.Store(uint64(missing))
				_ = itx.SendLinearReply(ctx, "missing bot perms", true)
			},
			PreCommand: func(ctx context.Context, cmd Command, itx *CommandInteraction) bool {
				preCmdCalled.Store(true)
				return true
			},
		})

		_ = client.RegisterCommand(Command{
			Name:                    "mod",
			Description:             "Moderation",
			RequiredUserPermissions: discord.BanMembersPermissionFlag | discord.KickMembersPermissionFlag,
			RequiredBotPermissions:  discord.BanMembersPermissionFlag | discord.ManageMessagesPermissionFlag,
			SlashCommandHandler: func(ctx context.Context, itx *CommandInteraction) error {
				return itx.SendLinearReply(ctx, "ok", true)
			},
		})
		_ = client.RegisterSubCommand(Command{
			Name:        "ping",
			Description: "Independent subcommand without perms",
			SlashCommandHandler: func(ctx context.Context, itx *CommandInteraction) error {
				return itx.SendLinearReply(ctx, "sub ok", true)
			},
		}, "mod")

		// DM (no member) fails user check before bot check or PreCommand.
		recDM := httptest.NewRecorder()
		client.ServeHTTP(recDM, signedInteractionRequest(t, priv, `{"id":"1","application_id":"123456789012345678","type":2,"token":"t","app_permissions":"0","data":{"id":"2","name":"mod","type":1}}`))
		if recDM.Code != http.StatusOK || !userHookCalled.Load() || botHookCalled.Load() || preCmdCalled.Load() {
			t.Fatalf("DM check = code:%d user:%t bot:%t pre:%t", recDM.Code, userHookCalled.Load(), botHookCalled.Load(), preCmdCalled.Load())
		}
		if discord.PermissionFlags(lastMissingUsr.Load()) != (discord.BanMembersPermissionFlag | discord.KickMembersPermissionFlag) {
			t.Fatalf("missing user flags = %d, want Ban|Kick", lastMissingUsr.Load())
		}

		// User has Kick only; missing BanMembers should be reported.
		userHookCalled.Store(false)
		recPartial := httptest.NewRecorder()
		kickMask := strconv.FormatUint(uint64(discord.KickMembersPermissionFlag), 10)
		client.ServeHTTP(recPartial, signedInteractionRequest(t, priv, `{"id":"2","application_id":"123456789012345678","type":2,"token":"t","app_permissions":"0","member":{"permissions":"`+kickMask+`"},"data":{"id":"2","name":"mod","type":1}}`))
		if !userHookCalled.Load() || discord.PermissionFlags(lastMissingUsr.Load()) != discord.BanMembersPermissionFlag {
			t.Fatalf("partial user perms = hook:%t missing:%d", userHookCalled.Load(), lastMissingUsr.Load())
		}

		// User has Administrator, bot only has BanMembers -> MissingBotPermissions fires with ManageMessages.
		userHookCalled.Store(false)
		adminMask := strconv.FormatUint(uint64(discord.AdministratorPermissionFlag), 10)
		banMask := strconv.FormatUint(uint64(discord.BanMembersPermissionFlag), 10)
		recBotMiss := httptest.NewRecorder()
		client.ServeHTTP(recBotMiss, signedInteractionRequest(t, priv, `{"id":"3","application_id":"123456789012345678","type":2,"token":"t","app_permissions":"`+banMask+`","member":{"permissions":"`+adminMask+`"},"data":{"id":"2","name":"mod","type":1}}`))
		if userHookCalled.Load() || !botHookCalled.Load() || preCmdCalled.Load() {
			t.Fatalf("bot miss = user:%t bot:%t pre:%t", userHookCalled.Load(), botHookCalled.Load(), preCmdCalled.Load())
		}
		if discord.PermissionFlags(lastMissingBot.Load()) != discord.ManageMessagesPermissionFlag {
			t.Fatalf("missing bot flags = %d, want ManageMessages", lastMissingBot.Load())
		}

		// Bot Administrator satisfies RequiredBotPermissions.
		botHookCalled.Store(false)
		recOK := httptest.NewRecorder()
		client.ServeHTTP(recOK, signedInteractionRequest(t, priv, `{"id":"4","application_id":"123456789012345678","type":2,"token":"t","app_permissions":"`+adminMask+`","member":{"permissions":"`+adminMask+`"},"data":{"id":"2","name":"mod","type":1}}`))
		if recOK.Code != http.StatusOK || !preCmdCalled.Load() || !strings.Contains(recOK.Body.String(), "ok") {
			t.Fatalf("admin pass = (%d, %s), pre=%t", recOK.Code, recOK.Body.String(), preCmdCalled.Load())
		}

		// Subcommand remains independent of parent's RequiredUserPermissions / RequiredBotPermissions.
		recSub := httptest.NewRecorder()
		client.ServeHTTP(recSub, signedInteractionRequest(t, priv, `{"id":"5","application_id":"123456789012345678","type":2,"token":"t","app_permissions":"0","member":{"permissions":"0"},"data":{"id":"2","name":"mod","type":1,"options":[{"name":"ping","type":1}]}}`))
		if recSub.Code != http.StatusOK || !strings.Contains(recSub.Body.String(), "sub ok") {
			t.Fatalf("independent subcommand failed = (%d, %s)", recSub.Code, recSub.Body.String())
		}
	})

	t.Run("FallbackToCommandErrorHook", func(t *testing.T) {
		var seenErr atomic.Pointer[error]
		client, priv := newTestClientPair(t, ClientHooks{
			CommandError: func(ctx context.Context, cmd Command, itx *CommandInteraction, err error) {
				seenErr.Store(&err)
				_ = itx.SendLinearReply(ctx, err.Error(), true)
			},
		})

		_ = client.RegisterCommand(Command{
			Name:                    "fallback",
			Description:             "Fallback perm check",
			RequiredUserPermissions: discord.ManageGuildPermissionFlag,
			RequiredBotPermissions:  discord.SendMessagesPermissionFlag,
			SlashCommandHandler: func(ctx context.Context, itx *CommandInteraction) error {
				return itx.SendLinearReply(ctx, "ok", true)
			},
		})

		recUserErr := httptest.NewRecorder()
		client.ServeHTTP(recUserErr, signedInteractionRequest(t, priv, `{"id":"1","application_id":"123456789012345678","type":2,"token":"t","app_permissions":"0","member":{"permissions":"0"},"data":{"id":"2","name":"fallback","type":1}}`))
		if errPtr := seenErr.Load(); errPtr == nil || !errors.Is(*errPtr, ErrMissingUserPermissions) {
			t.Fatalf("expected ErrMissingUserPermissions fallback, got %v", errPtr)
		}

		seenErr.Store(nil)
		mgrMask := strconv.FormatUint(uint64(discord.ManageGuildPermissionFlag), 10)
		recBotErr := httptest.NewRecorder()
		client.ServeHTTP(recBotErr, signedInteractionRequest(t, priv, `{"id":"2","application_id":"123456789012345678","type":2,"token":"t","app_permissions":"0","member":{"permissions":"`+mgrMask+`"},"data":{"id":"2","name":"fallback","type":1}}`))
		if errPtr := seenErr.Load(); errPtr == nil || !errors.Is(*errPtr, ErrMissingBotPermissions) {
			t.Fatalf("expected ErrMissingBotPermissions fallback, got %v", errPtr)
		}
	})
}

func TestClientCommandTimeoutAndShutdown(t *testing.T) {
	t.Parallel()

	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	pubHex := hex.EncodeToString(pub)

	t.Run("TimeoutFiresCommandErrorWithLiveParentCtxAndPostCommand", func(t *testing.T) {
		var (
			seenErr    atomic.Pointer[error]
			postCalled atomic.Bool
			hookCtxErr atomic.Bool
		)

		client := NewClient(ClientConfig{
			Token:                 testBotToken("123456789012345678"),
			PublicKey:             pubHex,
			AckTimeout:            500 * time.Millisecond,
			DefaultCommandTimeout: 20 * time.Millisecond,
			Hooks: ClientHooks{
				CommandError: func(ctx context.Context, cmd Command, itx *CommandInteraction, err error) {
					seenErr.Store(&err)
					hookCtxErr.Store(ctx.Err() != nil)
					_ = itx.SendLinearReply(ctx, "timed out", true)
				},
				PostCommand: func(ctx context.Context, cmd Command, itx *CommandInteraction) {
					postCalled.Store(true)
				},
			},
		})
		defer func() { _ = client.Shutdown(t.Context()) }()

		_ = client.RegisterCommand(Command{
			Name:        "slowdefault",
			Description: "Uses client DefaultCommandTimeout",
			SlashCommandHandler: func(ctx context.Context, itx *CommandInteraction) error {
				<-ctx.Done()
				return nil
			},
		})
		_ = client.RegisterCommand(Command{
			Name:        "slowcustom",
			Description: "Overrides timeout",
			Timeout:     15 * time.Millisecond,
			SlashCommandHandler: func(ctx context.Context, itx *CommandInteraction) error {
				<-ctx.Done()
				return errors.New("partial work canceled")
			},
		})

		for _, name := range []string{"slowdefault", "slowcustom"} {
			seenErr.Store(nil)
			postCalled.Store(false)
			rec := httptest.NewRecorder()
			client.ServeHTTP(rec, signedInteractionRequest(t, priv, `{"id":"1","application_id":"123456789012345678","type":2,"token":"t","app_permissions":"0","data":{"id":"2","name":"`+name+`","type":1}}`))
			if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "timed out") {
				t.Fatalf("%s status = (%d, %s), want 200 timed out", name, rec.Code, rec.Body.String())
			}
			if errPtr := seenErr.Load(); errPtr == nil || !errors.Is(*errPtr, ErrCommandTimeout) {
				t.Fatalf("%s err = %v, want ErrCommandTimeout", name, errPtr)
			}
			if hookCtxErr.Load() {
				t.Fatalf("%s expected pre-timeout ctx in CommandError hook", name)
			}
			if !postCalled.Load() {
				t.Fatalf("%s expected PostCommand hook to run after timeout", name)
			}
		}
	})

	t.Run("ShutdownCancelsTimedCommandWithoutReportingTimeout", func(t *testing.T) {
		var seenErr atomic.Pointer[error]
		started := make(chan struct{})

		client := NewClient(ClientConfig{
			Token:                 testBotToken("123456789012345678"),
			PublicKey:             pubHex,
			AckTimeout:            30 * time.Millisecond,
			DefaultCommandTimeout: 5 * time.Second,
			Hooks: ClientHooks{
				CommandError: func(ctx context.Context, cmd Command, itx *CommandInteraction, err error) {
					seenErr.Store(&err)
				},
			},
		})

		_ = client.RegisterCommand(Command{
			Name:        "longwait",
			Description: "Waits for ctx",
			SlashCommandHandler: func(ctx context.Context, itx *CommandInteraction) error {
				close(started)
				<-ctx.Done()
				return ctx.Err()
			},
		})

		httpDone := make(chan struct{})
		go func() {
			rec := httptest.NewRecorder()
			client.ServeHTTP(rec, signedInteractionRequest(t, priv, `{"id":"1","application_id":"123456789012345678","type":2,"token":"t","app_permissions":"0","data":{"id":"2","name":"longwait","type":1}}`))
			close(httpDone)
		}()

		<-started
		if err := client.Shutdown(t.Context()); err != nil {
			t.Fatalf("Shutdown: %v", err)
		}
		<-httpDone

		errPtr := seenErr.Load()
		if errPtr == nil || !errors.Is(*errPtr, context.Canceled) {
			t.Fatalf("expected context.Canceled on Shutdown, got %v", errPtr)
		}
		if errors.Is(*errPtr, ErrCommandTimeout) {
			t.Fatalf("shutdown should not misreport ErrCommandTimeout, got %v", *errPtr)
		}
	})
}

func TestClientDefaultCommandErrorHook(t *testing.T) {
	t.Parallel()

	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	var logBuf bytes.Buffer
	var logMu sync.Mutex
	var patchCount atomic.Int32
	var patchBodies []string
	cmdDone := make(chan struct{}, 8)

	token := testBotToken("123456789012345678")
	client := NewClient(ClientConfig{
		Token:       token,
		PublicKey:   hex.EncodeToString(pub),
		AckTimeout:  500 * time.Millisecond,
		Trace:       true,
		TraceLogger: log.New(&syncBuffer{mu: &logMu, buf: &logBuf}, "", 0),
		Hooks: ClientHooks{
			PostCommand: func(ctx context.Context, cmd Command, itx *CommandInteraction) {
				cmdDone <- struct{}{}
			},
		},
		Rest: rest.NewRestClient(rest.RestClientConfig{
			Token:   token,
			BaseURL: "https://discord.invalid/api/v10",
			HTTPClient: &http.Client{
				Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
					if r.Method == http.MethodPatch && strings.HasSuffix(r.URL.Path, "/messages/@original") {
						b, _ := io.ReadAll(r.Body)
						patchCount.Add(1)
						logMu.Lock()
						patchBodies = append(patchBodies, string(b))
						logMu.Unlock()
					}
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     make(http.Header),
						Body:       io.NopCloser(strings.NewReader(`{"id":"1"}`)),
					}, nil
				}),
			},
		}),
	})
	defer func() { _ = client.Shutdown(t.Context()) }()

	_ = client.RegisterCommand(Command{
		Name: "errinline", Description: "Returns error inline",
		SlashCommandHandler: func(ctx context.Context, itx *CommandInteraction) error {
			return errors.New("db connection dropped")
		},
	})
	_ = client.RegisterCommand(Command{
		Name: "panicinline", Description: "Panics inline",
		SlashCommandHandler: func(ctx context.Context, itx *CommandInteraction) error {
			panic("boom panic trace")
		},
	})
	_ = client.RegisterCommand(Command{
		Name: "respondederr", Description: "Replies then errors",
		SlashCommandHandler: func(ctx context.Context, itx *CommandInteraction) error {
			if err := itx.SendLinearReply(ctx, "initial reply", false); err != nil {
				return err
			}
			return errors.New("post-reply boom")
		},
	})
	_ = client.RegisterCommand(Command{
		Name: "deferrederr", Description: "Defers then errors",
		SlashCommandHandler: func(ctx context.Context, itx *CommandInteraction) error {
			if err := itx.Defer(ctx, true); err != nil {
				return err
			}
			return errors.New("post-defer boom")
		},
	})
	_ = client.RegisterCommand(Command{
		Name: "permerr", Description: "Needs ManageGuild",
		RequiredUserPermissions: discord.ManageGuildPermissionFlag,
		SlashCommandHandler: func(ctx context.Context, itx *CommandInteraction) error {
			return itx.SendLinearReply(ctx, "ok", true)
		},
	})

	for _, name := range []string{"errinline", "panicinline", "permerr"} {
		rec := httptest.NewRecorder()
		client.ServeHTTP(rec, signedInteractionRequest(t, priv, `{"id":"1","application_id":"123456789012345678","type":2,"token":"t","app_permissions":"0","member":{"permissions":"0"},"data":{"id":"2","name":"`+name+`","type":1}}`))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200", name, rec.Code)
		}
		if name != "permerr" {
			<-cmdDone
		}
		var res discord.ResponseMessage
		if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
			t.Fatalf("%s decode: %v", name, err)
		}
		if res.Data == nil || res.Data.Content != defaultCommandErrorMessage || res.Data.Flags&discord.EphemeralMessageFlag == 0 {
			t.Fatalf("%s unexpected response = %+v", name, res.Data)
		}
	}

	for _, name := range []string{"respondederr", "deferrederr"} {
		before := patchCount.Load()
		rec := httptest.NewRecorder()
		client.ServeHTTP(rec, signedInteractionRequest(t, priv, `{"id":"1","application_id":"123456789012345678","type":2,"token":"t","app_permissions":"0","data":{"id":"2","name":"`+name+`","type":1}}`))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200", name, rec.Code)
		}
		<-cmdDone
		if patchCount.Load() != before+1 {
			t.Fatalf("%s expected REST PATCH @original, patchCount=%d", name, patchCount.Load())
		}
	}

	logMu.Lock()
	logs := logBuf.String()
	bodies := append([]string(nil), patchBodies...)
	logMu.Unlock()

	for _, wantLog := range []string{"db connection dropped", "handler panic: boom panic trace", "TestClientDefaultCommandErrorHook", "goroutine ", ErrMissingUserPermissions.Error()} {
		if !strings.Contains(logs, wantLog) {
			t.Fatalf("expected trace logs to contain %q, got:\n%s", wantLog, logs)
		}
	}
	if len(bodies) != 2 || !strings.Contains(bodies[0], defaultCommandErrorMessage) || !strings.Contains(bodies[1], defaultCommandErrorMessage) {
		t.Fatalf("expected PATCH bodies to carry default error message, got %v", bodies)
	}
}

func TestClientWorkerPoolReuseAndTimeoutIsolation(t *testing.T) {
	t.Parallel()

	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	client := NewClient(ClientConfig{
		Token:                 testBotToken("123456789012345678"),
		PublicKey:             hex.EncodeToString(pub),
		AckTimeout:            500 * time.Millisecond,
		MaxConcurrentHandlers: 2,
		Hooks: ClientHooks{
			CommandError: func(ctx context.Context, cmd Command, itx *CommandInteraction, err error) {
				_ = itx.SendLinearReply(ctx, err.Error(), true)
			},
		},
	})

	_ = client.RegisterCommand(Command{
		Name: "notimeout", Description: "No timeout configured",
		SlashCommandHandler: func(ctx context.Context, itx *CommandInteraction) error {
			if _, ok := ctx.Deadline(); ok {
				return errors.New("unexpected deadline when timeout disabled")
			}
			return itx.SendLinearReply(ctx, "ok", true)
		},
	})
	_ = client.RegisterCommand(Command{
		Name: "timed", Description: "Timed command",
		Timeout: 15 * time.Millisecond,
		SlashCommandHandler: func(ctx context.Context, itx *CommandInteraction) error {
			if _, ok := ctx.Deadline(); !ok {
				return errors.New("expected deadline when timeout configured")
			}
			<-ctx.Done()
			return nil
		},
	})

	// Reject non-POST method early.
	recGet := httptest.NewRecorder()
	client.ServeHTTP(recGet, httptest.NewRequest(http.MethodGet, "/", nil))
	if recGet.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET status = %d, want 405", recGet.Code)
	}

	// Sequential timed + untimed requests share the capped pool without leaking deadlines.
	for i := range 6 {
		target := "notimeout"
		wantBody := `"ok"`
		if i%2 == 0 {
			target = "timed"
			wantBody = ErrCommandTimeout.Error()
		}
		rec := httptest.NewRecorder()
		client.ServeHTTP(rec, signedInteractionRequest(t, priv, `{"id":"1","application_id":"123456789012345678","type":2,"token":"t","app_permissions":"0","data":{"id":"2","name":"`+target+`","type":1}}`))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), wantBody) {
			t.Fatalf("iter %d (%s) = (%d, %s), want %s", i, target, rec.Code, rec.Body.String(), wantBody)
		}
	}

	client.workers.mu.Lock()
	spawned := client.workers.workers
	client.workers.mu.Unlock()
	if spawned < 1 || spawned > 2 {
		t.Fatalf("workers = %d, want in [1, 2]", spawned)
	}

	if err := client.Shutdown(t.Context()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	client.workers.mu.Lock()
	remaining := client.workers.workers
	client.workers.mu.Unlock()
	if remaining != 0 {
		t.Fatalf("workers after Shutdown = %d, want 0", remaining)
	}

	t.Run("IdleShrinkWakeupAndInvalidJSONRelease", func(t *testing.T) {
		p := NewClient(ClientConfig{
			Token:                 testBotToken("123456789012345678"),
			PublicKey:             hex.EncodeToString(pub),
			AckTimeout:            500 * time.Millisecond,
			MaxConcurrentHandlers: 1,
		})
		p.workers.idleTimeout = 15 * time.Millisecond
		defer func() { _ = p.Shutdown(t.Context()) }()

		holding := make(chan struct{})
		releaseHold := make(chan struct{})
		_ = p.RegisterCommand(Command{
			Name: "hold", Description: "Hold briefly",
			SlashCommandHandler: func(ctx context.Context, itx *CommandInteraction) error {
				select {
				case holding <- struct{}{}:
				default:
				}
				<-releaseHold
				return itx.SendLinearReply(ctx, "ok", true)
			},
			AutoCompleteHandler: func(ctx context.Context, itx *CommandInteraction) ([]discord.CommandOptionChoice, error) {
				return []discord.CommandOptionChoice{{Name: "a", Value: "a"}}, nil
			},
		})

		// First invalid JSON on type 2 and type 4 releases slot cleanly.
		for _, typ := range []string{"2", "4"} {
			recBad := httptest.NewRecorder()
			p.ServeHTTP(recBad, signedInteractionRequest(t, priv, `{"type":`+typ+`,"data":123}`))
			if recBad.Code != http.StatusBadRequest {
				t.Fatalf("type %s invalid json = %d, want 400", typ, recBad.Code)
			}
		}

		// Waiter blocked at MaxConcurrentHandlers=1 wakes via notifyCh once slot frees before 250ms budget.
		done1 := make(chan int, 1)
		go func() {
			rec1 := httptest.NewRecorder()
			p.ServeHTTP(rec1, signedInteractionRequest(t, priv, `{"id":"1","application_id":"123456789012345678","type":2,"token":"t","app_permissions":"0","data":{"id":"2","name":"hold","type":1}}`))
			done1 <- rec1.Code
		}()
		<-holding

		doneAC := make(chan int, 1)
		go func() {
			recAC := httptest.NewRecorder()
			p.ServeHTTP(recAC, signedInteractionRequest(t, priv, `{"id":"2","application_id":"123456789012345678","type":4,"token":"t","app_permissions":"0","data":{"id":"2","name":"hold","type":1}}`))
			doneAC <- recAC.Code
		}()

		time.Sleep(10 * time.Millisecond)
		close(releaseHold)

		if code := <-done1; code != http.StatusOK {
			t.Fatalf("held command = %d, want 200", code)
		}
		if code := <-doneAC; code != http.StatusOK {
			t.Fatalf("queued autocomplete = %d, want 200", code)
		}

		// Wait for idle worker shrink.
		deadline := time.Now().Add(300 * time.Millisecond)
		for time.Now().Before(deadline) {
			p.workers.mu.Lock()
			w := p.workers.workers
			p.workers.mu.Unlock()
			if w == 0 {
				return
			}
			time.Sleep(5 * time.Millisecond)
		}
		t.Fatal("expected idle worker to exit after idleTimeout")
	})
}

type syncBuffer struct {
	mu  *sync.Mutex
	buf *bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Write(p)
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return fn(r)
}
