package tempest

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/amatsagu/tempest/discord"
)

const (
	sessionPending uint32 = iota
	sessionResponded
	sessionTimedOut
)

const semaphoreWaitBudget = 250 * time.Millisecond

var (
	bodyPingResponse              = fmt.Appendf(nil, `{"type":%d}`, discord.PongResponseType)
	bodyAcknowledgeResponse       = fmt.Appendf(nil, `{"type":%d}`, discord.DeferredUpdateMessageResponseType)
	bodyDeferredPublicResponse    = fmt.Appendf(nil, `{"type":%d}`, discord.DeferredChannelMessageWithSourceResponseType)
	bodyDeferredEphemeralResponse = fmt.Appendf(nil, `{"type":%d,"data":{"flags":%d}}`, discord.DeferredChannelMessageWithSourceResponseType, discord.EphemeralMessageFlag)
	bodyUnknownCommandResponse    = fmt.Appendf(nil, `{"type":%d,"data":{"content":"Oh uh.. It looks like you tried to use outdated/unknown slash command. Please report this bug to bot owner.","flags":%d}}`, discord.ChannelMessageWithSourceResponseType, discord.EphemeralMessageFlag)

	errInvalidJSONObject = errors.New("expected json object")
	errFieldNotFound     = errors.New("type field not found")
)

type responsePayload struct {
	buf  *bytes.Buffer
	data []byte
}

type httpSession struct {
	client     *Client
	responseCh chan responsePayload
	state      atomic.Uint32
	refs       atomic.Int32
}

func (c *Client) acquireSession() *httpSession {
	s := c.sessionPool.Get().(*httpSession)
	s.client = c
	s.state.Store(sessionPending)
	s.refs.Store(2)

	select {
	case old := <-s.responseCh:
		if old.buf != nil {
			c.releaseBuffer(old.buf)
		}
	default:
	}

	return s
}

func (s *httpSession) releaseRef() {
	if s.refs.Add(-1) != 0 {
		return
	}

	select {
	case leftover := <-s.responseCh:
		if leftover.buf != nil {
			s.client.releaseBuffer(leftover.buf)
		}
	default:
	}

	c := s.client
	s.client = nil
	if c != nil && c.sessionPool != nil {
		c.sessionPool.Put(s)
	}
}

func (s *httpSession) tryRespond(data []byte, buf *bytes.Buffer) bool {
	if !s.state.CompareAndSwap(sessionPending, sessionResponded) {
		return false
	}

	s.responseCh <- responsePayload{data: data, buf: buf}
	return true
}

func (s *httpSession) finishEmpty() {
	if s.state.CompareAndSwap(sessionPending, sessionResponded) {
		s.responseCh <- responsePayload{}
	}
}

func (s *httpSession) hasResponded() bool {
	return s.state.Load() == sessionResponded
}

type mergedValueCtx struct {
	context.Context
	vals context.Context
}

func (m mergedValueCtx) Value(key any) any {
	if v := m.vals.Value(key); v != nil {
		return v
	}
	return m.Context.Value(key)
}

func (c *Client) interactionContext(rCtx context.Context, s *httpSession) (context.Context, context.CancelFunc, func()) {
	parent := c.baseCtx
	if rCtx != nil && rCtx != context.Background() && rCtx != context.TODO() {
		parent = mergedValueCtx{Context: c.baseCtx, vals: rCtx}
	}

	if rCtx == nil || rCtx.Done() == nil {
		return parent, nil, nil
	}

	ctx, cancel := context.WithCancel(parent)
	stop := context.AfterFunc(rCtx, func() {
		if !s.hasResponded() {
			cancel()
		}
	})

	return ctx, cancel, func() { stop() }
}

func (c *Client) acquireTimer(d time.Duration) *time.Timer {
	if c.timerPool == nil {
		return time.NewTimer(d)
	}

	t := c.timerPool.Get().(*time.Timer)
	t.Reset(d)
	return t
}

func (c *Client) releaseTimer(t *time.Timer) {
	if !t.Stop() {
		select {
		case <-t.C:
		default:
		}
	}

	if c.timerPool != nil {
		c.timerPool.Put(t)
	}
}

func (c *Client) acquireLimitedReader(r io.Reader, limit int64) *io.LimitedReader {
	if c.readerPool == nil {
		return &io.LimitedReader{R: r, N: limit}
	}

	lr := c.readerPool.Get().(*io.LimitedReader)
	lr.R = r
	lr.N = limit
	return lr
}

func (c *Client) releaseLimitedReader(lr *io.LimitedReader) {
	if c.readerPool != nil {
		lr.R = nil
		c.readerPool.Put(lr)
	}
}

func (c *Client) acquireBuffer() *bytes.Buffer {
	if c.bufferPool == nil {
		b := new(bytes.Buffer)
		b.Grow(32 * 1024)
		return b
	}

	buf := c.bufferPool.Get().(*bytes.Buffer)
	buf.Reset()
	return buf
}

func (c *Client) releaseBuffer(buf *bytes.Buffer) {
	if buf == nil {
		return
	}

	if c.bufferPool != nil && buf.Cap() <= maxPooledBodyBufferCap {
		buf.Reset()
		c.bufferPool.Put(buf)
	}
}

// Handles Discord HTTP interaction webhooks with Ed25519 signature verification
// and inline initial response writing. Implements [http.Handler].
func (c *Client) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if c.closed.Load() {
		http.Error(w, "service shutting down", http.StatusServiceUnavailable)
		return
	}

	rawData, buf, verified := c.verifyRequest(r, c.PublicKey, maxRequestBodySize)
	if !verified {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	defer c.releaseBuffer(buf)

	itxType, err := peekInteractionType(rawData)
	if err != nil {
		c.tracef("Failed to peek interaction type: %v", err)
		http.Error(w, "bad request - invalid body json payload", http.StatusBadRequest)
		return
	}

	if itxType == discord.PingInteractionType {
		c.writeJSON(w, bodyPingResponse)
		return
	}

	reqCtx := r.Context()
	if !c.tryAcquireSlotHTTP(reqCtx) {
		http.Error(w, "service unavailable", http.StatusServiceUnavailable)
		return
	}

	switch itxType {
	case discord.ApplicationCommandInteractionType:
		itx := new(CommandInteraction)
		if err := json.Unmarshal(rawData, itx); err != nil {
			c.releaseSlot()
			c.tracef("Failed to unmarshal command interaction: %v", err)
			http.Error(w, "bad request - invalid body json payload", http.StatusBadRequest)
			return
		}

		session := c.acquireSession()
		itx.Client = c
		itx.session = session

		c.wg.Add(1)
		go c.runHTTPCommand(reqCtx, session, itx)
		c.awaitResponse(reqCtx, w, session)

	case discord.MessageComponentInteractionType:
		itx := new(ComponentInteraction)
		if err := json.Unmarshal(rawData, itx); err != nil {
			c.releaseSlot()
			c.tracef("Failed to unmarshal component interaction: %v", err)
			http.Error(w, "bad request - invalid body json payload", http.StatusBadRequest)
			return
		}

		session := c.acquireSession()
		itx.Client = c
		itx.session = session

		c.wg.Add(1)
		go c.runHTTPComponent(reqCtx, session, itx)
		c.awaitResponse(reqCtx, w, session)

	case discord.ApplicationCommandAutoCompleteInteractionType:
		itx := new(CommandInteraction)
		if err := json.Unmarshal(rawData, itx); err != nil {
			c.releaseSlot()
			c.tracef("Failed to unmarshal autocomplete interaction: %v", err)
			http.Error(w, "bad request - invalid body json payload", http.StatusBadRequest)
			return
		}

		itx.Client = c
		c.serveAutocompleteHTTP(w, reqCtx, itx)

	case discord.ModalSubmitInteractionType:
		itx := new(ModalInteraction)
		if err := json.Unmarshal(rawData, itx); err != nil {
			c.releaseSlot()
			c.tracef("Failed to unmarshal modal interaction: %v", err)
			http.Error(w, "bad request - invalid body json payload", http.StatusBadRequest)
			return
		}

		session := c.acquireSession()
		itx.Client = c
		itx.session = session

		c.wg.Add(1)
		go c.runHTTPModal(reqCtx, session, itx)
		c.awaitResponse(reqCtx, w, session)

	default:
		c.releaseSlot()
		http.Error(w, "bad request - unsupported interaction type", http.StatusBadRequest)
	}
}

func (c *Client) runHTTPCommand(reqCtx context.Context, session *httpSession, itx *CommandInteraction) {
	defer c.wg.Done()
	defer c.releaseSlot()
	defer session.releaseRef()
	defer session.finishEmpty()

	ctx, cancel, stop := c.interactionContext(reqCtx, session)
	if cancel != nil {
		defer cancel()
	}
	if stop != nil {
		defer stop()
	}

	_ = c.dispatchCommand(ctx, itx)
}

func (c *Client) runHTTPComponent(reqCtx context.Context, session *httpSession, itx *ComponentInteraction) {
	defer c.wg.Done()
	defer c.releaseSlot()
	defer session.releaseRef()
	defer session.finishEmpty()

	ctx, cancel, stop := c.interactionContext(reqCtx, session)
	if cancel != nil {
		defer cancel()
	}
	if stop != nil {
		defer stop()
	}

	_ = c.dispatchComponent(ctx, itx)
}

func (c *Client) runHTTPModal(reqCtx context.Context, session *httpSession, itx *ModalInteraction) {
	defer c.wg.Done()
	defer c.releaseSlot()
	defer session.releaseRef()
	defer session.finishEmpty()

	ctx, cancel, stop := c.interactionContext(reqCtx, session)
	if cancel != nil {
		defer cancel()
	}
	if stop != nil {
		defer stop()
	}

	_ = c.dispatchModal(ctx, itx)
}

func (c *Client) serveAutocompleteHTTP(w http.ResponseWriter, reqCtx context.Context, itx *CommandInteraction) {
	c.wg.Add(1)
	defer c.wg.Done()
	defer c.releaseSlot()

	ctx := c.baseCtx
	if reqCtx != nil && reqCtx != context.Background() && reqCtx != context.TODO() {
		ctx = mergedValueCtx{Context: c.baseCtx, vals: reqCtx}
	}

	choices, err := c.runAutoComplete(ctx, itx)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	buf := c.acquireBuffer()
	defer c.releaseBuffer(buf)

	res := discord.ResponseAutoComplete{
		Type: discord.AutocompleteResponseType,
		Data: &discord.ResponseAutoCompleteData{Choices: choices},
	}
	if err := json.MarshalWrite(buf, &res); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	c.writeJSON(w, buf.Bytes())
}

func (c *Client) writeSessionPayload(w http.ResponseWriter, payload responsePayload) {
	if len(payload.data) > 0 {
		c.writeJSON(w, payload.data)
	} else {
		w.WriteHeader(http.StatusNoContent)
	}

	if payload.buf != nil {
		c.releaseBuffer(payload.buf)
	}
}

func (c *Client) awaitResponse(reqCtx context.Context, w http.ResponseWriter, session *httpSession) {
	defer session.releaseRef()

	timer := c.acquireTimer(c.ackTimeout)
	defer c.releaseTimer(timer)

	var done <-chan struct{}
	if reqCtx != nil {
		done = reqCtx.Done()
	}

	select {
	case payload := <-session.responseCh:
		c.writeSessionPayload(w, payload)

	case <-timer.C:
		if session.state.CompareAndSwap(sessionPending, sessionTimedOut) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		c.writeSessionPayload(w, <-session.responseCh)

	case <-done:
		if session.state.CompareAndSwap(sessionPending, sessionTimedOut) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		c.writeSessionPayload(w, <-session.responseCh)
	}
}

func (c *Client) tryAcquireSlotHTTP(reqCtx context.Context) bool {
	if c.sem == nil {
		return true
	}

	select {
	case c.sem <- struct{}{}:
		return true
	default:
	}

	timer := c.acquireTimer(semaphoreWaitBudget)
	defer c.releaseTimer(timer)

	var done <-chan struct{}
	if reqCtx != nil {
		done = reqCtx.Done()
	}

	select {
	case c.sem <- struct{}{}:
		return true
	case <-timer.C:
		return false
	case <-done:
		return false
	case <-c.baseCtx.Done():
		return false
	}
}

func (c *Client) releaseSlot() {
	if c.sem != nil {
		<-c.sem
	}
}

func missingUserPermissions(required discord.PermissionFlags, itx *CommandInteraction) discord.PermissionFlags {
	if required == 0 {
		return 0
	}
	if itx.Member == nil {
		return required
	}
	if itx.Member.PermissionFlags&discord.AdministratorPermissionFlag != 0 {
		return 0
	}
	return required &^ itx.Member.PermissionFlags
}

func missingBotPermissions(required discord.PermissionFlags, itx *CommandInteraction) discord.PermissionFlags {
	if required == 0 {
		return 0
	}
	if itx.PermissionFlags&discord.AdministratorPermissionFlag != 0 {
		return 0
	}
	return required &^ itx.PermissionFlags
}

func (c *Client) dispatchCommand(ctx context.Context, itx *CommandInteraction) error {
	cmd, ok := c.resolveCommand(itx)
	if !ok {
		c.tracef("Unknown command %q (interaction ID = %s).", itx.Data.Name, itx.ID.String())
		if itx.session != nil {
			itx.session.tryRespond(bodyUnknownCommandResponse, nil)
		}
		return fmt.Errorf("%w: %s", ErrUnknownCommand, itx.Data.Name)
	}

	if cmd.SlashCommandHandler == nil {
		return fmt.Errorf("command %q has nil SlashCommandHandler", itx.Data.Name)
	}

	if missing := missingUserPermissions(cmd.RequiredUserPermissions, itx); missing != 0 {
		err := fmt.Errorf("%w: missing 0x%x", ErrMissingUserPermissions, missing)
		c.tracef("Command %q rejected user permissions (interaction ID = %s): missing 0x%x.", itx.Data.Name, itx.ID.String(), missing)
		if c.hooks.MissingUserPermissions != nil {
			c.hooks.MissingUserPermissions(ctx, cmd, itx, missing)
		} else if c.hooks.CommandError != nil {
			c.hooks.CommandError(ctx, cmd, itx, err)
		}
		return err
	}

	if missing := missingBotPermissions(cmd.RequiredBotPermissions, itx); missing != 0 {
		err := fmt.Errorf("%w: missing 0x%x", ErrMissingBotPermissions, missing)
		c.tracef("Command %q rejected bot permissions (interaction ID = %s): missing 0x%x.", itx.Data.Name, itx.ID.String(), missing)
		if c.hooks.MissingBotPermissions != nil {
			c.hooks.MissingBotPermissions(ctx, cmd, itx, missing)
		} else if c.hooks.CommandError != nil {
			c.hooks.CommandError(ctx, cmd, itx, err)
		}
		return err
	}

	c.tracef("Dispatching command %q (interaction ID = %s).", itx.Data.Name, itx.ID.String())

	if c.hooks.PreCommand != nil && !c.hooks.PreCommand(ctx, cmd, itx) {
		return nil
	}

	parentCtx := ctx
	runCtx := parentCtx
	timeout := cmd.Timeout
	if timeout <= 0 {
		timeout = c.defaultCommandTimeout
	}

	var cancelTimeout context.CancelFunc
	if timeout > 0 {
		runCtx, cancelTimeout = context.WithTimeout(parentCtx, timeout)
		defer cancelTimeout()
	}

	var start time.Time
	if c.trace {
		start = time.Now()
	}

	err := callCommand(runCtx, cmd.SlashCommandHandler, itx)
	if c.trace {
		c.tracef("Command %q completed in %s.", cmd.Name, time.Since(start))
	}

	if cancelTimeout != nil && runCtx.Err() == context.DeadlineExceeded && parentCtx.Err() == nil {
		if err == nil || errors.Is(err, context.DeadlineExceeded) {
			err = ErrCommandTimeout
		} else {
			err = fmt.Errorf("%w: %w", ErrCommandTimeout, err)
		}
	}

	if err != nil {
		c.tracef("Command %q failed (interaction ID = %s): %v", itx.Data.Name, itx.ID.String(), err)
		if c.hooks.CommandError != nil {
			c.hooks.CommandError(parentCtx, cmd, itx, err)
		}
	}

	if c.hooks.PostCommand != nil {
		c.hooks.PostCommand(parentCtx, cmd, itx)
	}

	return err
}

func (c *Client) runAutoComplete(ctx context.Context, itx *CommandInteraction) ([]discord.CommandOptionChoice, error) {
	cmd, ok := c.resolveCommand(itx)
	if !ok || cmd.AutoCompleteHandler == nil {
		c.tracef("Dropped autocomplete for %q (interaction ID = %s).", itx.Data.Name, itx.ID.String())
		return nil, nil
	}

	c.tracef("Dispatching autocomplete for %q (interaction ID = %s).", itx.Data.Name, itx.ID.String())

	choices, err := callAutoComplete(ctx, cmd.AutoCompleteHandler, itx)
	if err != nil {
		c.tracef("Autocomplete %q failed (interaction ID = %s): %v", itx.Data.Name, itx.ID.String(), err)
		if c.hooks.CommandError != nil {
			c.hooks.CommandError(ctx, cmd, itx, err)
		}
	}

	return choices, err
}

func (c *Client) dispatchComponent(ctx context.Context, itx *ComponentInteraction) error {
	handler, params, extra, n, ok := c.components.match(itx.Data.CustomID)
	if !ok {
		c.tracef("Dropped unhandled component %q (interaction ID = %s).", itx.Data.CustomID, itx.ID.String())
		return fmt.Errorf("%w: %s", ErrUnknownComponent, itx.Data.CustomID)
	}

	itx.params = params
	itx.extraParams = extra
	itx.paramCount = n

	c.tracef("Dispatching component %q (interaction ID = %s).", itx.Data.CustomID, itx.ID.String())

	if c.hooks.PreComponent != nil && !c.hooks.PreComponent(ctx, itx) {
		return nil
	}

	err := callComponent(ctx, handler, itx)
	if err != nil {
		c.tracef("Component %q failed (interaction ID = %s): %v", itx.Data.CustomID, itx.ID.String(), err)
		if c.hooks.ComponentError != nil {
			c.hooks.ComponentError(ctx, itx, err)
		}
	}

	if c.hooks.PostComponent != nil {
		c.hooks.PostComponent(ctx, itx)
	}

	return err
}

func (c *Client) dispatchModal(ctx context.Context, itx *ModalInteraction) error {
	handler, params, extra, n, ok := c.modals.match(itx.Data.CustomID)
	if !ok {
		c.tracef("Dropped unhandled modal %q (interaction ID = %s).", itx.Data.CustomID, itx.ID.String())
		return fmt.Errorf("%w: %s", ErrUnknownModal, itx.Data.CustomID)
	}

	itx.params = params
	itx.extraParams = extra
	itx.paramCount = n

	c.tracef("Dispatching modal %q (interaction ID = %s).", itx.Data.CustomID, itx.ID.String())

	if c.hooks.PreModal != nil && !c.hooks.PreModal(ctx, itx) {
		return nil
	}

	err := callModal(ctx, handler, itx)
	if err != nil {
		c.tracef("Modal %q failed (interaction ID = %s): %v", itx.Data.CustomID, itx.ID.String(), err)
		if c.hooks.ModalError != nil {
			c.hooks.ModalError(ctx, itx, err)
		}
	}

	if c.hooks.PostModal != nil {
		c.hooks.PostModal(ctx, itx)
	}

	return err
}

func recoverHandlerPanic(r any) error {
	if rErr, ok := r.(error); ok {
		return fmt.Errorf("handler panic: %w", rErr)
	}
	return fmt.Errorf("handler panic: %v", r)
}

func callCommand(ctx context.Context, fn CommandHandler, itx *CommandInteraction) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = recoverHandlerPanic(r)
		}
	}()
	return fn(ctx, itx)
}

func callAutoComplete(ctx context.Context, fn AutoCompleteHandler, itx *CommandInteraction) (choices []discord.CommandOptionChoice, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = recoverHandlerPanic(r)
		}
	}()
	return fn(ctx, itx)
}

func callComponent(ctx context.Context, fn ComponentHandler, itx *ComponentInteraction) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = recoverHandlerPanic(r)
		}
	}()
	return fn(ctx, itx)
}

func callModal(ctx context.Context, fn ModalHandler, itx *ModalInteraction) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = recoverHandlerPanic(r)
		}
	}()
	return fn(ctx, itx)
}

func (c *Client) writeJSON(w http.ResponseWriter, data []byte) {
	w.Header().Set("Content-Type", ContentTypeJSON)
	if _, err := w.Write(data); err != nil {
		c.tracef("Failed to write response: %v", err)
	}
}

func (c *Client) verifyRequest(r *http.Request, key ed25519.PublicKey, maxSize int64) (rawData []byte, buf *bytes.Buffer, ok bool) {
	signature := r.Header.Get("X-Signature-Ed25519")
	if len(signature) != ed25519.SignatureSize*2 {
		return nil, nil, false
	}

	var sig [ed25519.SignatureSize]byte
	if !decodeHex(sig[:], signature) {
		return nil, nil, false
	}
	if sig[ed25519.SignatureSize-1]&224 != 0 {
		return nil, nil, false
	}

	timestamp := r.Header.Get("X-Signature-Timestamp")
	if timestamp == "" {
		return nil, nil, false
	}

	buf = c.acquireBuffer()
	buf.WriteString(timestamp)

	defer func() {
		if err := r.Body.Close(); err != nil {
			c.tracef("Failed to close request body: %v", err)
		}
	}()

	lr := c.acquireLimitedReader(r.Body, maxSize)
	_, err := buf.ReadFrom(lr)
	c.releaseLimitedReader(lr)
	if err != nil {
		c.releaseBuffer(buf)
		return nil, nil, false
	}

	if ed25519.Verify(key, buf.Bytes(), sig[:]) {
		return buf.Bytes()[len(timestamp):], buf, true
	}

	c.releaseBuffer(buf)
	return nil, nil, false
}

func decodeHex(dst []byte, src string) bool {
	if len(src) != len(dst)*2 {
		return false
	}

	for i := range dst {
		high, ok := hexNibble(src[i*2])
		if !ok {
			return false
		}
		low, ok := hexNibble(src[i*2+1])
		if !ok {
			return false
		}
		dst[i] = high<<4 | low
	}

	return true
}

func hexNibble(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	default:
		return 0, false
	}
}

func skipJSONSpace(data []byte, i int) int {
	for i < len(data) {
		switch data[i] {
		case ' ', '\t', '\r', '\n':
			i++
		default:
			return i
		}
	}
	return i
}

func peekInteractionType(data []byte) (discord.InteractionType, error) {
	n := len(data)
	i := skipJSONSpace(data, 0)
	if i >= n || data[i] != '{' {
		return 0, errInvalidJSONObject
	}
	i++

	first := true
	for {
		i = skipJSONSpace(data, i)
		if i >= n {
			return 0, errInvalidJSONObject
		}
		if data[i] == '}' {
			return 0, errFieldNotFound
		}
		if !first {
			if data[i] != ',' {
				return 0, errInvalidJSONObject
			}
			i = skipJSONSpace(data, i+1)
			if i >= n {
				return 0, errInvalidJSONObject
			}
		}
		first = false

		if data[i] != '"' {
			return 0, errInvalidJSONObject
		}
		i++
		keyStart := i
		for i < n && data[i] != '"' {
			if data[i] == '\\' {
				return peekInteractionTypeFallback(data)
			}
			i++
		}
		if i >= n {
			return 0, errInvalidJSONObject
		}
		key := data[keyStart:i]
		i++

		i = skipJSONSpace(data, i)
		if i >= n || data[i] != ':' {
			return 0, errInvalidJSONObject
		}
		i = skipJSONSpace(data, i+1)
		if i >= n {
			return 0, errInvalidJSONObject
		}

		if len(key) == 4 && string(key) == "type" {
			return parseInteractionTypeToken(data, i)
		}

		switch data[i] {
		case '"':
			i++
			for i < n && data[i] != '"' {
				if data[i] == '\\' {
					i += 2
					continue
				}
				i++
			}
			if i >= n {
				return 0, errInvalidJSONObject
			}
			i++
		case '{', '[':
			depth := 1
			inStr := false
			i++
			for i < n && depth > 0 {
				ch := data[i]
				if inStr {
					if ch == '\\' {
						i += 2
						continue
					}
					if ch == '"' {
						inStr = false
					}
					i++
					continue
				}
				switch ch {
				case '"':
					inStr = true
				case '{', '[':
					depth++
				case '}', ']':
					depth--
				}
				i++
			}
			if depth != 0 {
				return 0, errInvalidJSONObject
			}
		default:
			for i < n {
				ch := data[i]
				if ch == ',' || ch == '}' || ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
					break
				}
				i++
			}
		}
	}
}

func parseInteractionTypeToken(data []byte, i int) (discord.InteractionType, error) {
	n := len(data)
	if i >= n || data[i] < '0' || data[i] > '9' {
		return 0, errInvalidJSONObject
	}

	var val uint64
	if data[i] == '0' {
		i++
		if i < n && data[i] >= '0' && data[i] <= '9' {
			return 0, errInvalidJSONObject
		}
	} else {
		for i < n && data[i] >= '0' && data[i] <= '9' {
			val = val*10 + uint64(data[i]-'0')
			if val > 255 {
				return 0, errInvalidJSONObject
			}
			i++
		}
	}

	i = skipJSONSpace(data, i)
	if i >= n || (data[i] != ',' && data[i] != '}') {
		return 0, errInvalidJSONObject
	}

	return discord.InteractionType(val), nil
}

func peekInteractionTypeFallback(data []byte) (discord.InteractionType, error) {
	dec := jsontext.NewDecoder(bytes.NewReader(data))

	tok, err := dec.ReadToken()
	if err != nil || tok.Kind() != '{' {
		return 0, errInvalidJSONObject
	}

	for dec.PeekKind() != '}' {
		keyTok, err := dec.ReadToken()
		if err != nil {
			return 0, err
		}

		if keyTok.Kind() == '"' && keyTok.String() == "type" {
			valTok, err := dec.ReadToken()
			if err != nil {
				return 0, err
			}
			if valTok.Kind() != '0' {
				return 0, errInvalidJSONObject
			}
			u, err := valTok.Uint()
			if err != nil || u > 255 {
				return 0, errInvalidJSONObject
			}
			return discord.InteractionType(u), nil
		}

		if err := dec.SkipValue(); err != nil {
			return 0, err
		}
	}

	return 0, errFieldNotFound
}
