package commands

import (
	"fmt"

	"github.com/amatsagu/tempest/v2"
)

func Register(client *tempest.Client) ([]tempest.Command, error) {
	ping := newPingCommand()
	echo := newEchoCommand()
	embed := newEmbedCommand()
	slow := newSlowCommand()
	color := newColorCommand()

	definitions := []tempest.Command{
		ping.Definition(),
		echo.Definition(),
		embed.Definition(),
		slow.Definition(),
		color.Definition(),
	}

	for _, definition := range definitions {
		if err := client.RegisterCommand(definition); err != nil {
			return nil, fmt.Errorf("register /%s: %w", definition.Name, err)
		}
	}

	return definitions, nil
}
