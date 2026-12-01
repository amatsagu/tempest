package components

import (
	"context"

	"github.com/amatsagu/tempest/v2"
	"github.com/amatsagu/tempest/v2/discord"

	"github.com/amatsagu/tempest/v2-example/util"
)

func (c *panelCommand) handleSubmitForm(ctx context.Context, itx *tempest.ModalInteraction) error {
	title := itx.GetInputValue(titleInputID)
	details := itx.GetInputValue(detailsInputID)

	if title == "" {
		title = "Untitled"
	}

	card := util.Embed(title, details)

	return itx.AcknowledgeWithMessage(ctx, discord.ResponseMessageData{Embeds: []discord.Embed{card}}, true)
}
