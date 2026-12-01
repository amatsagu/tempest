package contextmenu

import (
	"fmt"

	"github.com/amatsagu/tempest/v2"
)

func Register(client *tempest.Client) ([]tempest.Command, error) {
	userInfo := newUserInfoCommand()
	quote := newQuoteCommand()
	publish := newPublishCommand()

	definitions := []tempest.Command{
		userInfo.Definition(),
		quote.Definition(),
		publish.Definition(),
	}

	for _, definition := range definitions {
		if err := client.RegisterCommand(definition); err != nil {
			return nil, fmt.Errorf("register %s: %w", definition.Name, err)
		}
	}

	return definitions, nil
}
