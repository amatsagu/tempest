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
	"runtime/debug"
	"sync/atomic"
	"time"

	"github.com/amatsagu/tempest/v2/discord"
)

const (
	sessionPending uint32 = iota
	sessionResponded
	sessionTimedOut
)

const defaultCommandErrorMessage = "Something went wrong while running this command. Please try again later."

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

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rawData, buf, verified := c.verifyRequest(r, c.PublicKey, maxRequestBodySize)
	if !verified {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	// The buffer backs rawData only until the interaction is parsed. Release it
	// before waiting on the handler/ack so pooled buffers are not held for the
	// whole handler lifetime; the closure sees the cleared variable.
	defer func() { c.releaseBuffer(buf) }()

	itxType, err := peekInteractionType(rawData)
	if err != nil {
		if c.trace {
			c.tracef("Failed to peek interaction type: %v", err)
		}
		http.Error(w, "bad request - invalid body json payload", http.StatusBadRequest)
		return
	}

	if itxType == discord.PingInteractionType {
		c.writeJSON(w, bodyPingResponse)
		return
	}

	reqCtx := r.Context()

	switch itxType {
	case discord.ApplicationCommandInteractionType,
		discord.MessageComponentInteractionType,
		discord.ModalSubmitInteractionType:
		slot, ok := c.workers.acquire(reqCtx)
		if !ok {
			http.Error(w, "service unavailable", http.StatusServiceUnavailable)
			return
		}

		task := workerTask{
			reqCtx: reqCtx,
			kind:   itxType,
		}

		var unmarshalErr error
		switch itxType {
		case discord.ApplicationCommandInteractionType:
			itx := new(CommandInteraction)
			unmarshalErr = itx.UnmarshalJSON(rawData)
			if unmarshalErr == nil {
				session := c.acquireSession()
				itx.Client = c
				itx.session = session
				task.session = session
				task.cmd = itx
			}

		case discord.MessageComponentInteractionType:
			itx := new(ComponentInteraction)
			unmarshalErr = itx.UnmarshalJSON(rawData)
			if unmarshalErr == nil {
				session := c.acquireSession()
				itx.Client = c
				itx.session = session
				task.session = session
				task.cmp = itx
			}

		case discord.ModalSubmitInteractionType:
			itx := new(ModalInteraction)
			unmarshalErr = itx.UnmarshalJSON(rawData)
			if unmarshalErr == nil {
				session := c.acquireSession()
				itx.Client = c
				itx.session = session
				task.session = session
				task.mdl = itx
			}
		}

		if unmarshalErr != nil {
			c.workers.releaseUnused(slot)
			if c.trace {
				c.tracef("Failed to unmarshal interaction type %d: %v", itxType, unmarshalErr)
			}
			http.Error(w, "bad request - invalid body json payload", http.StatusBadRequest)
			return
		}

		c.releaseBuffer(buf)
		buf = nil

		slot.ch <- task
		c.awaitResponse(reqCtx, w, task.session)

	case discord.ApplicationCommandAutoCompleteInteractionType:
		if !c.workers.acquireInline(reqCtx) {
			http.Error(w, "service unavailable", http.StatusServiceUnavailable)
			return
		}

		itx := new(CommandInteraction)
		if err := itx.UnmarshalJSON(rawData); err != nil {
			c.workers.releaseInline()
			if c.trace {
				c.tracef("Failed to unmarshal autocomplete interaction: %v", err)
			}
			http.Error(w, "bad request - invalid body json payload", http.StatusBadRequest)
			return
		}

		c.releaseBuffer(buf)
		buf = nil

		itx.Client = c
		c.serveAutocompleteHTTP(w, reqCtx, itx)

	default:
		http.Error(w, "bad request - unsupported interaction type", http.StatusBadRequest)
	}
}

func (c *Client) serveAutocompleteHTTP(w http.ResponseWriter, reqCtx context.Context, itx *CommandInteraction) {
	defer c.workers.releaseInline()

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
		if c.trace {
			c.tracef("Unknown command %q (interaction ID = %d).", itx.Data.Name, itx.ID)
		}
		if itx.session != nil {
			itx.session.tryRespond(bodyUnknownCommandResponse, nil)
		}
		return fmt.Errorf("%w: %s", ErrUnknownCommand, itx.Data.Name)
	}

	if cmd.SlashCommandHandler == nil {
		err := fmt.Errorf("command %q has nil SlashCommandHandler", itx.Data.Name)
		c.handleCommandError(ctx, cmd, itx, err)
		return err
	}

	if missing := missingUserPermissions(cmd.RequiredUserPermissions, itx); missing != 0 {
		err := fmt.Errorf("%w: missing 0x%x", ErrMissingUserPermissions, missing)
		if c.hooks.MissingUserPermissions != nil {
			if c.trace {
				c.tracef("Command %q rejected user permissions (interaction ID = %d): missing 0x%x.", itx.Data.Name, itx.ID, missing)
			}
			c.hooks.MissingUserPermissions(ctx, cmd, itx, missing)
		} else {
			c.handleCommandError(ctx, cmd, itx, err)
		}
		return err
	}

	if missing := missingBotPermissions(cmd.RequiredBotPermissions, itx); missing != 0 {
		err := fmt.Errorf("%w: missing 0x%x", ErrMissingBotPermissions, missing)
		if c.hooks.MissingBotPermissions != nil {
			if c.trace {
				c.tracef("Command %q rejected bot permissions (interaction ID = %d): missing 0x%x.", itx.Data.Name, itx.ID, missing)
			}
			c.hooks.MissingBotPermissions(ctx, cmd, itx, missing)
		} else {
			c.handleCommandError(ctx, cmd, itx, err)
		}
		return err
	}

	if c.trace {
		c.tracef("Dispatching command %q (interaction ID = %d).", itx.Data.Name, itx.ID)
	}

	if c.hooks.PreCommand != nil && !c.hooks.PreCommand(ctx, cmd, itx) {
		return nil
	}

	timeout := cmd.Timeout
	if timeout <= 0 {
		timeout = c.defaultCommandTimeout
	}

	var start time.Time
	if c.trace {
		start = time.Now()
	}

	var err error
	if timeout > 0 {
		runCtx, cancelTimeout := context.WithTimeout(ctx, timeout)
		err = callCommand(runCtx, cmd.SlashCommandHandler, itx)
		if runCtx.Err() == context.DeadlineExceeded && ctx.Err() == nil {
			if err == nil || errors.Is(err, context.DeadlineExceeded) {
				err = ErrCommandTimeout
			} else {
				err = fmt.Errorf("%w: %w", ErrCommandTimeout, err)
			}
		}
		cancelTimeout()
	} else {
		err = callCommand(ctx, cmd.SlashCommandHandler, itx)
	}

	if c.trace {
		c.tracef("Command %q completed in %s.", cmd.Name, time.Since(start))
	}

	if err != nil {
		c.handleCommandError(ctx, cmd, itx, err)
	}

	if c.hooks.PostCommand != nil {
		c.hooks.PostCommand(ctx, cmd, itx)
	}

	return err
}

func (c *Client) handleCommandError(ctx context.Context, cmd Command, itx *CommandInteraction, err error) {
	if c.hooks.CommandError != nil {
		if c.trace {
			if stack := extractPanicStack(err); len(stack) > 0 {
				c.tracef("Command %q failed (interaction ID = %d): %v\n%s", itx.Data.Name, itx.ID, err, stack)
			} else {
				c.tracef("Command %q failed (interaction ID = %d): %v", itx.Data.Name, itx.ID, err)
			}
		}
		c.hooks.CommandError(ctx, cmd, itx, err)
		return
	}

	c.defaultCommandError(ctx, cmd, itx, err)
}

func (c *Client) defaultCommandError(ctx context.Context, cmd Command, itx *CommandInteraction, err error) {
	if c.trace {
		stack := extractPanicStack(err)
		if len(stack) == 0 {
			stack = debug.Stack()
		}
		c.tracef("Command %q failed (interaction ID = %d): %v\n%s", cmd.Name, itx.ID, err, stack)
	}

	if itx == nil || ctx == nil || ctx.Err() != nil {
		return
	}

	var replyErr error
	if itx.Responded() {
		replyErr = itx.EditLinearReply(ctx, defaultCommandErrorMessage, true)
	} else {
		replyErr = itx.SendLinearReply(ctx, defaultCommandErrorMessage, true)
	}

	if replyErr != nil && c.trace {
		c.tracef("Default CommandError reply failed for %q (interaction ID = %d): %v", cmd.Name, itx.ID, replyErr)
	}
}

func (c *Client) runAutoComplete(ctx context.Context, itx *CommandInteraction) ([]discord.CommandOptionChoice, error) {
	cmd, ok := c.resolveCommand(itx)
	if !ok || cmd.AutoCompleteHandler == nil {
		if c.trace {
			c.tracef("Dropped autocomplete for %q (interaction ID = %d).", itx.Data.Name, itx.ID)
		}
		return nil, nil
	}

	if c.trace {
		c.tracef("Dispatching autocomplete for %q (interaction ID = %d).", itx.Data.Name, itx.ID)
	}

	choices, err := callAutoComplete(ctx, cmd.AutoCompleteHandler, itx)
	if err != nil {
		if c.trace {
			if stack := extractPanicStack(err); len(stack) > 0 {
				c.tracef("Autocomplete %q failed (interaction ID = %d): %v\n%s", itx.Data.Name, itx.ID, err, stack)
			} else {
				c.tracef("Autocomplete %q failed (interaction ID = %d): %v\n%s", itx.Data.Name, itx.ID, err, debug.Stack())
			}
		}
		if c.hooks.CommandError != nil {
			c.hooks.CommandError(ctx, cmd, itx, err)
		}
	}

	return choices, err
}

func (c *Client) dispatchComponent(ctx context.Context, itx *ComponentInteraction) error {
	handler, params, extra, n, ok := c.components.match(itx.Data.CustomID)
	if !ok {
		if c.trace {
			c.tracef("Dropped unhandled component %q (interaction ID = %d).", itx.Data.CustomID, itx.ID)
		}
		return fmt.Errorf("%w: %s", ErrUnknownComponent, itx.Data.CustomID)
	}

	itx.params = params
	itx.extraParams = extra
	itx.paramCount = n

	if c.trace {
		c.tracef("Dispatching component %q (interaction ID = %d).", itx.Data.CustomID, itx.ID)
	}

	if c.hooks.PreComponent != nil && !c.hooks.PreComponent(ctx, itx) {
		return nil
	}

	err := callComponent(ctx, handler, itx)
	if err != nil {
		if c.trace {
			if stack := extractPanicStack(err); len(stack) > 0 {
				c.tracef("Component %q failed (interaction ID = %d): %v\n%s", itx.Data.CustomID, itx.ID, err, stack)
			} else {
				c.tracef("Component %q failed (interaction ID = %d): %v", itx.Data.CustomID, itx.ID, err)
			}
		}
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
		if c.trace {
			c.tracef("Dropped unhandled modal %q (interaction ID = %d).", itx.Data.CustomID, itx.ID)
		}
		return fmt.Errorf("%w: %s", ErrUnknownModal, itx.Data.CustomID)
	}

	itx.params = params
	itx.extraParams = extra
	itx.paramCount = n

	if c.trace {
		c.tracef("Dispatching modal %q (interaction ID = %d).", itx.Data.CustomID, itx.ID)
	}

	if c.hooks.PreModal != nil && !c.hooks.PreModal(ctx, itx) {
		return nil
	}

	err := callModal(ctx, handler, itx)
	if err != nil {
		if c.trace {
			if stack := extractPanicStack(err); len(stack) > 0 {
				c.tracef("Modal %q failed (interaction ID = %d): %v\n%s", itx.Data.CustomID, itx.ID, err, stack)
			} else {
				c.tracef("Modal %q failed (interaction ID = %d): %v", itx.Data.CustomID, itx.ID, err)
			}
		}
		if c.hooks.ModalError != nil {
			c.hooks.ModalError(ctx, itx, err)
		}
	}

	if c.hooks.PostModal != nil {
		c.hooks.PostModal(ctx, itx)
	}

	return err
}

type handlerPanicError struct {
	err   error
	raw   any
	stack []byte
}

func (e *handlerPanicError) Error() string {
	if e.err != nil {
		return "handler panic: " + e.err.Error()
	}
	return fmt.Sprintf("handler panic: %v", e.raw)
}

func (e *handlerPanicError) Unwrap() error {
	return e.err
}

func extractPanicStack(err error) []byte {
	if pErr, ok := errors.AsType[*handlerPanicError](err); ok {
		return pErr.stack
	}
	return nil
}

func recoverHandlerPanic(r any) error {
	p := &handlerPanicError{
		raw:   r,
		stack: debug.Stack(),
	}
	if rErr, ok := r.(error); ok {
		p.err = rErr
	}
	return p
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
	if r.ContentLength > maxSize {
		return nil, nil, false
	}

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

	defer func() {
		if err := r.Body.Close(); err != nil && c.trace {
			c.tracef("Failed to close request body: %v", err)
		}
	}()

	buf = c.acquireBuffer()
	buf.WriteString(timestamp)

	lr := c.acquireLimitedReader(r.Body, maxSize+1)
	_, err := buf.ReadFrom(lr)
	c.releaseLimitedReader(lr)
	if err != nil || int64(buf.Len()-len(timestamp)) > maxSize {
		c.releaseBuffer(buf)
		return nil, nil, false
	}

	verify := c.verifySignature
	if verify == nil {
		verify = ed25519.Verify
	}
	if verify(key, buf.Bytes(), sig[:]) {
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
