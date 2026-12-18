package tempest

import "github.com/amatsagu/tempest/v2/discord"

// Recursively scans components for the first interactive component satisfying filter.
func FindInteractiveComponent[CC discord.AnyComponent, T discord.InteractiveComponent](components []CC, filter func(T) bool) (component T, found bool) {
	for _, cmp := range components {
		switch c := any(cmp).(type) {
		case T:
			if filter(c) {
				return c, true
			}
		case discord.ActionRowComponent:
			if found, ok := FindInteractiveComponent(c.Components, filter); ok {
				return found, true
			}
		case discord.SectionComponent:
			if c.Accessory == nil {
				continue
			}

			if found, ok := FindInteractiveComponent([]discord.AccessoryComponent{c.Accessory}, filter); ok {
				return found, true
			}
		case discord.ContainerComponent:
			if found, ok := FindInteractiveComponent(c.Components, filter); ok {
				return found, true
			}
		case discord.CollapsibleComponent:
			for _, item := range c.Items {
				if found, ok := FindInteractiveComponent(item.Components, filter); ok {
					return found, true
				}
			}
		case discord.OverflowMenuComponent:
			for _, group := range c.Groups {
				if found, ok := FindInteractiveComponent(group.Components, filter); ok {
					return found, true
				}
			}
		case discord.LabelComponent:
			if casted, ok := c.Component.(T); ok && filter(casted) {
				return casted, true
			}
		}
	}

	return component, found
}
