package tempest

import (
	"context"
	json "encoding/json/v2"
	"errors"
	"net/http"

	"github.com/amatsagu/tempest/v2/discord"
)

var errNoHTTPSession = errors.New("tempest: interaction has no active HTTP session")

// Reports whether an initial response has already been sent for this interaction.
func (ic *interactionContext) Responded() bool {
	return ic.responded
}

func (ic *interactionContext) param(name string) (string, bool) {
	inline := min(int(ic.paramCount), maxInlinePatternParams)
	for i := range inline {
		if ic.params[i].name == name {
			return ic.params[i].value, true
		}
	}

	for _, p := range ic.extraParams {
		if p.name == name {
			return p.value, true
		}
	}

	return "", false
}

// Returns the matched wildcard value from the registered custom_id pattern (or "" if absent).
func (itx *ComponentInteraction) PathValue(name string) string {
	v, _ := itx.param(name)
	return v
}

// Returns the matched wildcard value from the registered custom_id pattern and whether it exists.
func (itx *ComponentInteraction) Param(name string) (string, bool) {
	return itx.param(name)
}

// Returns the matched wildcard value from the registered custom_id pattern (or "" if absent).
func (itx *ModalInteraction) PathValue(name string) string {
	v, _ := itx.param(name)
	return v
}

// Returns the matched wildcard value from the registered custom_id pattern and whether it exists.
func (itx *ModalInteraction) Param(name string) (string, bool) {
	return itx.param(name)
}

func (ic *interactionContext) respondCheck(ctx context.Context) error {
	if ic.Client == nil || ic.session == nil {
		return errNoHTTPSession
	}

	if ctx != nil {
		return ctx.Err()
	}

	return nil
}

func (ic *interactionContext) respondStatic(ctx context.Context, payload []byte) error {
	if err := ic.respondCheck(ctx); err != nil {
		return err
	}

	if ic.session.tryRespond(payload, nil) {
		return nil
	}

	if ic.session.state.Load() == sessionTimedOut {
		return ErrAckTimeout
	}
	return ErrAlreadyResponded
}

func (ic *interactionContext) respondJSON(ctx context.Context, v any) error {
	if err := ic.respondCheck(ctx); err != nil {
		return err
	}

	buf := ic.Client.acquireBuffer()
	if err := json.MarshalWrite(buf, v); err != nil {
		ic.Client.releaseBuffer(buf)
		return err
	}

	if ic.session.tryRespond(buf.Bytes(), buf) {
		return nil
	}

	ic.Client.releaseBuffer(buf)
	if ic.session.state.Load() == sessionTimedOut {
		return ErrAckTimeout
	}
	return ErrAlreadyResponded
}

func (ic *interactionContext) respondMessage(ctx context.Context, typ discord.ResponseType, data *discord.ResponseMessageData) error {
	res := discord.ResponseMessage{Type: typ, Data: data}
	return ic.respondJSON(ctx, &res)
}

func (ic *interactionContext) respondModal(ctx context.Context, data *discord.ResponseModalData) error {
	res := discord.ResponseModal{Type: discord.ModalResponseType, Data: data}
	return ic.respondJSON(ctx, &res)
}

func (ic *interactionContext) acknowledge(ctx context.Context) error {
	if ic.deferred || ic.responded {
		return ErrAlreadyDeferred
	}

	err := ic.respondStatic(ctx, bodyAcknowledgeResponse)
	if err == nil {
		ic.deferred = true
	}
	return err
}

func (ic *interactionContext) deferReply(ctx context.Context, ephemeral bool) error {
	if ic.deferred || ic.responded {
		return ErrAlreadyDeferred
	}

	payload := bodyDeferredPublicResponse
	if ephemeral {
		payload = bodyDeferredEphemeralResponse
	}

	err := ic.respondStatic(ctx, payload)
	if err == nil {
		ic.deferred = true
	}
	return err
}

func (ic *interactionContext) acknowledgeMessage(ctx context.Context, typ discord.ResponseType, reply discord.ResponseMessageData, ephemeral bool) error {
	if ephemeral {
		reply.Flags |= discord.EphemeralMessageFlag
	}
	if ic.responded {
		return ErrAlreadyResponded
	}

	err := ic.respondMessage(ctx, typ, &reply)
	if err == nil {
		ic.responded = true
	}
	return err
}

func (ic *interactionContext) acknowledgeModal(ctx context.Context, modal discord.ResponseModalData) error {
	if ic.deferred || ic.responded {
		return ErrAlreadyDeferred
	}

	err := ic.respondModal(ctx, &modal)
	if err == nil {
		ic.responded = true
	}
	return err
}

func (ic *interactionContext) editOriginal(ctx context.Context, itx *discord.Interaction, content discord.ResponseMessageData, files []File) error {
	endpoint := formatWebhookRoute(uint64(itx.ApplicationID.Snowflake), itx.Token, "/messages/@original")
	if len(files) > 0 {
		return ic.Client.Rest.RequestWithFiles(ctx, http.MethodPatch, endpoint, content, files, nil)
	}

	return ic.Client.Rest.Request(ctx, http.MethodPatch, endpoint, content, nil)
}

func (ic *interactionContext) deleteOriginal(ctx context.Context, itx *discord.Interaction) error {
	return ic.Client.Rest.Request(ctx, http.MethodDelete, formatWebhookRoute(uint64(itx.ApplicationID.Snowflake), itx.Token, "/messages/@original"), nil, nil)
}

func (ic *interactionContext) sendFollowUp(ctx context.Context, itx *discord.Interaction, content discord.ResponseMessageData, ephemeral bool, files []File) (discord.Message, error) {
	if ephemeral {
		content.Flags |= discord.EphemeralMessageFlag
	}

	endpoint := formatWebhookRoute(uint64(itx.ApplicationID.Snowflake), itx.Token, "")
	var res discord.Message
	var err error
	if len(files) > 0 {
		err = ic.Client.Rest.RequestWithFiles(ctx, http.MethodPost, endpoint, content, files, &res)
	} else {
		err = ic.Client.Rest.Request(ctx, http.MethodPost, endpoint, content, &res)
	}
	if err != nil {
		return discord.Message{}, err
	}

	return res, nil
}

func (ic *interactionContext) editFollowUp(ctx context.Context, itx *discord.Interaction, messageID discord.MessageID, content discord.ResponseMessageData) error {
	return ic.Client.Rest.Request(ctx, http.MethodPatch, formatWebhookMessageRoute(uint64(itx.ApplicationID.Snowflake), itx.Token, uint64(messageID.Snowflake)), content, nil)
}

func (ic *interactionContext) deleteFollowUp(ctx context.Context, itx *discord.Interaction, messageID discord.MessageID) error {
	return ic.Client.Rest.Request(ctx, http.MethodDelete, formatWebhookMessageRoute(uint64(itx.ApplicationID.Snowflake), itx.Token, uint64(messageID.Snowflake)), nil, nil)
}

// --- CommandInteraction response helpers ---

func (itx *CommandInteraction) Defer(ctx context.Context, ephemeral bool) error {
	return itx.deferReply(ctx, ephemeral)
}

func (itx *CommandInteraction) SendReply(ctx context.Context, reply discord.ResponseMessageData, ephemeral bool, files []File) error {
	if ephemeral {
		reply.Flags |= discord.EphemeralMessageFlag
	}
	if itx.responded {
		return ErrAlreadyResponded
	}

	if itx.deferred {
		err := itx.editOriginal(ctx, &itx.Interaction, reply, files)
		if err == nil {
			itx.responded = true
		}
		return err
	}

	if len(files) > 0 {
		var err error
		if reply.Flags == 0 || reply.Flags == discord.EphemeralMessageFlag {
			err = itx.deferReply(ctx, reply.Flags != 0)
		} else {
			err = itx.respondMessage(ctx, discord.DeferredChannelMessageWithSourceResponseType, &discord.ResponseMessageData{Flags: reply.Flags})
			if err == nil {
				itx.deferred = true
			}
		}
		if err != nil {
			return err
		}

		err = itx.editOriginal(ctx, &itx.Interaction, reply, files)
		if err == nil {
			itx.responded = true
		}
		return err
	}

	return itx.acknowledgeMessage(ctx, discord.ChannelMessageWithSourceResponseType, reply, false)
}

func (itx *CommandInteraction) SendLinearReply(ctx context.Context, content string, ephemeral bool) error {
	return itx.SendReply(ctx, discord.ResponseMessageData{Content: content}, ephemeral, nil)
}

func (itx *CommandInteraction) SendModal(ctx context.Context, modal discord.ResponseModalData) error {
	return itx.acknowledgeModal(ctx, modal)
}

func (itx *CommandInteraction) EditReply(ctx context.Context, content discord.ResponseMessageData, ephemeral bool, files []File) error {
	if ephemeral {
		content.Flags |= discord.EphemeralMessageFlag
	}

	return itx.editOriginal(ctx, &itx.Interaction, content, files)
}

func (itx *CommandInteraction) EditLinearReply(ctx context.Context, content string, ephemeral bool) error {
	return itx.EditReply(ctx, discord.ResponseMessageData{Content: content}, ephemeral, nil)
}

func (itx *CommandInteraction) DeleteReply(ctx context.Context) error {
	return itx.deleteOriginal(ctx, &itx.Interaction)
}

func (itx *CommandInteraction) SendFollowUp(ctx context.Context, content discord.ResponseMessageData, ephemeral bool) (discord.Message, error) {
	return itx.sendFollowUp(ctx, &itx.Interaction, content, ephemeral, nil)
}

func (itx *CommandInteraction) SendLinearFollowUp(ctx context.Context, content string, ephemeral bool) (discord.Message, error) {
	return itx.SendFollowUp(ctx, discord.ResponseMessageData{Content: content}, ephemeral)
}

func (itx *CommandInteraction) SendFollowUpWithFiles(ctx context.Context, content discord.ResponseMessageData, ephemeral bool, files []File) (discord.Message, error) {
	return itx.sendFollowUp(ctx, &itx.Interaction, content, ephemeral, files)
}

func (itx *CommandInteraction) SendLinearFollowUpWithFiles(ctx context.Context, content string, ephemeral bool, files []File) (discord.Message, error) {
	return itx.SendFollowUpWithFiles(ctx, discord.ResponseMessageData{Content: content}, ephemeral, files)
}

func (itx *CommandInteraction) EditFollowUp(ctx context.Context, messageID discord.MessageID, content discord.ResponseMessageData) error {
	return itx.editFollowUp(ctx, &itx.Interaction, messageID, content)
}

func (itx *CommandInteraction) EditLinearFollowUp(ctx context.Context, messageID discord.MessageID, content string) error {
	return itx.EditFollowUp(ctx, messageID, discord.ResponseMessageData{Content: content})
}

func (itx *CommandInteraction) DeleteFollowUp(ctx context.Context, messageID discord.MessageID) error {
	return itx.deleteFollowUp(ctx, &itx.Interaction, messageID)
}

// --- ComponentInteraction response helpers ---

func (itx *ComponentInteraction) Acknowledge(ctx context.Context) error {
	return itx.acknowledge(ctx)
}

func (itx *ComponentInteraction) Defer(ctx context.Context, ephemeral bool) error {
	return itx.deferReply(ctx, ephemeral)
}

func (itx *ComponentInteraction) AcknowledgeWithMessage(ctx context.Context, reply discord.ResponseMessageData, ephemeral bool) error {
	return itx.acknowledgeMessage(ctx, discord.ChannelMessageWithSourceResponseType, reply, ephemeral)
}

func (itx *ComponentInteraction) AcknowledgeWithLinearMessage(ctx context.Context, content string, ephemeral bool) error {
	return itx.AcknowledgeWithMessage(ctx, discord.ResponseMessageData{Content: content}, ephemeral)
}

func (itx *ComponentInteraction) AcknowledgeWithModal(ctx context.Context, modal discord.ResponseModalData) error {
	return itx.acknowledgeModal(ctx, modal)
}

func (itx *ComponentInteraction) AcknowledgeWithUpdate(ctx context.Context, reply discord.ResponseMessageData) error {
	return itx.acknowledgeMessage(ctx, discord.UpdateMessageResponseType, reply, false)
}

func (itx *ComponentInteraction) AcknowledgeWithLinearUpdate(ctx context.Context, content string) error {
	return itx.AcknowledgeWithUpdate(ctx, discord.ResponseMessageData{Content: content})
}

func (itx *ComponentInteraction) EditOriginal(ctx context.Context, content discord.ResponseMessageData, files []File) error {
	return itx.editOriginal(ctx, &itx.Interaction, content, files)
}

func (itx *ComponentInteraction) EditLinearOriginal(ctx context.Context, content string) error {
	return itx.EditOriginal(ctx, discord.ResponseMessageData{Content: content}, nil)
}

func (itx *ComponentInteraction) DeleteOriginal(ctx context.Context) error {
	return itx.deleteOriginal(ctx, &itx.Interaction)
}

func (itx *ComponentInteraction) SendFollowUp(ctx context.Context, content discord.ResponseMessageData, ephemeral bool) (discord.Message, error) {
	return itx.sendFollowUp(ctx, &itx.Interaction, content, ephemeral, nil)
}

func (itx *ComponentInteraction) SendLinearFollowUp(ctx context.Context, content string, ephemeral bool) (discord.Message, error) {
	return itx.SendFollowUp(ctx, discord.ResponseMessageData{Content: content}, ephemeral)
}

func (itx *ComponentInteraction) SendFollowUpWithFiles(ctx context.Context, content discord.ResponseMessageData, ephemeral bool, files []File) (discord.Message, error) {
	return itx.sendFollowUp(ctx, &itx.Interaction, content, ephemeral, files)
}

func (itx *ComponentInteraction) EditFollowUp(ctx context.Context, messageID discord.MessageID, content discord.ResponseMessageData) error {
	return itx.editFollowUp(ctx, &itx.Interaction, messageID, content)
}

func (itx *ComponentInteraction) DeleteFollowUp(ctx context.Context, messageID discord.MessageID) error {
	return itx.deleteFollowUp(ctx, &itx.Interaction, messageID)
}

// --- ModalInteraction response helpers ---

func (itx *ModalInteraction) Acknowledge(ctx context.Context) error {
	return itx.acknowledge(ctx)
}

func (itx *ModalInteraction) Defer(ctx context.Context, ephemeral bool) error {
	return itx.deferReply(ctx, ephemeral)
}

func (itx *ModalInteraction) AcknowledgeWithMessage(ctx context.Context, response discord.ResponseMessageData, ephemeral bool) error {
	return itx.acknowledgeMessage(ctx, discord.ChannelMessageWithSourceResponseType, response, ephemeral)
}

func (itx *ModalInteraction) AcknowledgeWithLinearMessage(ctx context.Context, content string, ephemeral bool) error {
	return itx.AcknowledgeWithMessage(ctx, discord.ResponseMessageData{Content: content}, ephemeral)
}

func (itx *ModalInteraction) AcknowledgeWithUpdate(ctx context.Context, response discord.ResponseMessageData) error {
	return itx.acknowledgeMessage(ctx, discord.UpdateMessageResponseType, response, false)
}

func (itx *ModalInteraction) AcknowledgeWithLinearUpdate(ctx context.Context, content string) error {
	return itx.AcknowledgeWithUpdate(ctx, discord.ResponseMessageData{Content: content})
}

func (itx *ModalInteraction) EditOriginal(ctx context.Context, response discord.ResponseMessageData, files []File) error {
	return itx.editOriginal(ctx, &itx.Interaction, response, files)
}

func (itx *ModalInteraction) EditLinearOriginal(ctx context.Context, content string) error {
	return itx.EditOriginal(ctx, discord.ResponseMessageData{Content: content}, nil)
}

func (itx *ModalInteraction) DeleteOriginal(ctx context.Context) error {
	return itx.deleteOriginal(ctx, &itx.Interaction)
}

func (itx *ModalInteraction) SendFollowUp(ctx context.Context, content discord.ResponseMessageData, ephemeral bool) (discord.Message, error) {
	return itx.sendFollowUp(ctx, &itx.Interaction, content, ephemeral, nil)
}

func (itx *ModalInteraction) SendLinearFollowUp(ctx context.Context, content string, ephemeral bool) (discord.Message, error) {
	return itx.SendFollowUp(ctx, discord.ResponseMessageData{Content: content}, ephemeral)
}

func (itx *ModalInteraction) SendFollowUpWithFiles(ctx context.Context, content discord.ResponseMessageData, ephemeral bool, files []File) (discord.Message, error) {
	return itx.sendFollowUp(ctx, &itx.Interaction, content, ephemeral, files)
}

func (itx *ModalInteraction) EditFollowUp(ctx context.Context, messageID discord.MessageID, content discord.ResponseMessageData) error {
	return itx.editFollowUp(ctx, &itx.Interaction, messageID, content)
}

func (itx *ModalInteraction) DeleteFollowUp(ctx context.Context, messageID discord.MessageID) error {
	return itx.deleteFollowUp(ctx, &itx.Interaction, messageID)
}
