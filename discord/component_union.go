package discord

// Go doesn't support union types so we'll use partially hidden interfaces to create pseudo groups to duck type it.
// (please make pull request with better solution if you have any)

// AnyComponent is a union interface representing all possible Discord components.
// All component types must implement this interface.
//
// Avoid using this interface directly;
// instead look at its child interfaces -
// [MessageComponent], [ModalComponent], [InteractiveComponent], [LabelChildComponent], etc.
//
// https://docs.discord.com/developers/components/reference#component-object-component-types
type AnyComponent interface {
	_kind() ComponentType
}

// MessageComponent represents components that can be used inside the top level of messages,
// such as [ActionRowComponent] and [SectionComponent]s.
//
// A list of all valid types can be found on [Discord's website],
// though this interface intentionally excludes certain components that cannot appear by themselves (such as [SelectComponent]s).
//
// [Discord's website]: https://docs.discord.com/developers/components/reference#component-object-component-types
type MessageComponent interface {
	AnyComponent
	_messagecmp()
}

// ModalComponent represents components that can be used inside the top level of modals,
// such as [TextDisplayComponent]s and [LabelComponent]s.
//
// A list of all valid types can be found on [Discord's website],
// though this interface intentionally excludes certain components that cannot appear by themselves (such as [SelectComponent]s).
//
// [Discord's website]: https://docs.discord.com/developers/components/reference#component-object-component-types
type ModalComponent interface {
	AnyComponent
	_modalcmp()
}

// LayoutComponent represents message layout containers like Action Rows, Sections, Separators & Containers.
//
// These are used to control the final look of your custom message/modal.
//
// https://docs.discord.com/developers/components/reference#component-object-component-types
type LayoutComponent interface {
	AnyComponent
	_lcmp()
}

// InteractiveComponent is a component that can trigger interactions, like buttons or select menus.
// These can be placed inside Action Rows or used as accessories in sections.
// Use when you need a component that triggers a callback or response.
//
// https://docs.discord.com/developers/components/reference#component-object-component-types
type InteractiveComponent interface {
	AnyComponent
	_icmp()
}

// ContentComponent represents non-interactive visual components such as text, media, or files.
// These are used to display static content in sections or containers.
//
// https://docs.discord.com/developers/components/reference#component-object-component-types
type ContentComponent interface {
	AnyComponent
	_ccmp()
}

// LabelChildComponent represents components that can be used as the child of a [LabelComponent].
// Only one child component is allowed per label.
//
// Currently valid types: [TextInputComponent], [StringSelectComponent], [SelectComponent] (user/role/mentionable/channel selects), [FileUploadComponent], [RadioGroupComponent], [CheckboxGroupComponent], [CheckboxComponent] and [ColorPickerComponent].
//
// https://docs.discord.com/developers/components/reference#label-label-child-components
type LabelChildComponent interface {
	AnyComponent
	_lblcmp()
}

// ContainerChildComponent represents components that can be used as the child of a [ContainerComponent].
//
// Currently valid types: [ActionRowComponent], [TextDisplayComponent], [SectionComponent], [MediaGalleryComponent], [SeparatorComponent], [FileComponent] and [CollapsibleComponent].
//
// https://docs.discord.com/developers/components/reference#container-container-child-components
type ContainerChildComponent interface {
	AnyComponent
	_containercmp()
}

// CollapsibleChildComponent represents components that can be used inside a [CollapsibleItem].
//
// Currently valid types: [ActionRowComponent], [SectionComponent], [TextDisplayComponent], [MediaGalleryComponent], [FileComponent] and [SeparatorComponent].
//
// https://docs.discord.com/developers/components/reference#collapsible-collapsible-item-child-components
type CollapsibleChildComponent interface {
	AnyComponent
	_collapsiblecmp()
}

// ActionRowChildComponent represents components that can be used inside an [ActionRowComponent].
//
// Currently valid types: [ButtonComponent], [OverflowMenuComponent], [StringSelectComponent] and [SelectComponent] (user/role/mentionable/channel selects).
//
// https://docs.discord.com/developers/components/reference#action-row-action-row-child-components
type ActionRowChildComponent interface {
	AnyComponent
	_arowcmp()
}

// AccessoryComponent is a special subset of components that can be used as [SectionComponent] accessories.
// Only one accessory is allowed per section.
//
// Currently valid types: [ButtonComponent], [ThumbnailComponent] and [OverflowMenuComponent].
//
// https://docs.discord.com/developers/components/reference#section-section-structure
type AccessoryComponent interface {
	AnyComponent
	_acmp()
}

func (cmp ActionRowComponent) _kind() ComponentType { return cmp.Type }
func (cmp ActionRowComponent) _lcmp()               {}
func (cmp ActionRowComponent) _messagecmp()         {}
func (cmp ActionRowComponent) _containercmp()       {}
func (cmp ActionRowComponent) _collapsiblecmp()     {}

func (cmp ButtonComponent) _kind() ComponentType { return cmp.Type }
func (cmp ButtonComponent) _icmp()               {}
func (cmp ButtonComponent) _acmp()               {}
func (cmp ButtonComponent) _arowcmp()            {}

func (cmp StringSelectComponent) _kind() ComponentType { return cmp.Type }
func (cmp StringSelectComponent) _icmp()               {}
func (cmp StringSelectComponent) _lblcmp()             {}
func (cmp StringSelectComponent) _arowcmp()            {}

func (cmp TextInputComponent) _kind() ComponentType { return cmp.Type }
func (cmp TextInputComponent) _icmp()               {}
func (cmp TextInputComponent) _lblcmp()             {}

func (cmp SelectComponent) _kind() ComponentType { return cmp.Type }
func (cmp SelectComponent) _icmp()               {}
func (cmp SelectComponent) _lblcmp()             {}
func (cmp SelectComponent) _arowcmp()            {}

func (cmp SectionComponent) _kind() ComponentType { return cmp.Type }
func (cmp SectionComponent) _lcmp()               {}
func (cmp SectionComponent) _messagecmp()         {}
func (cmp SectionComponent) _containercmp()       {}
func (cmp SectionComponent) _collapsiblecmp()     {}

func (cmp TextDisplayComponent) _kind() ComponentType { return cmp.Type }
func (cmp TextDisplayComponent) _ccmp()               {}
func (cmp TextDisplayComponent) _messagecmp()         {}
func (cmp TextDisplayComponent) _modalcmp()           {}
func (cmp TextDisplayComponent) _containercmp()       {}
func (cmp TextDisplayComponent) _collapsiblecmp()     {}

func (cmp ThumbnailComponent) _kind() ComponentType { return cmp.Type }
func (cmp ThumbnailComponent) _ccmp()               {}
func (cmp ThumbnailComponent) _acmp()               {}

func (cmp MediaGalleryComponent) _kind() ComponentType { return cmp.Type }
func (cmp MediaGalleryComponent) _ccmp()               {}
func (cmp MediaGalleryComponent) _messagecmp()         {}
func (cmp MediaGalleryComponent) _containercmp()       {}
func (cmp MediaGalleryComponent) _collapsiblecmp()     {}

func (cmp FileComponent) _kind() ComponentType { return cmp.Type }
func (cmp FileComponent) _ccmp()               {}
func (cmp FileComponent) _messagecmp()         {}
func (cmp FileComponent) _containercmp()       {}
func (cmp FileComponent) _collapsiblecmp()     {}

func (cmp SeparatorComponent) _kind() ComponentType { return cmp.Type }
func (cmp SeparatorComponent) _lcmp()               {}
func (cmp SeparatorComponent) _messagecmp()         {}
func (cmp SeparatorComponent) _containercmp()       {}
func (cmp SeparatorComponent) _collapsiblecmp()     {}

func (cmp ContainerComponent) _kind() ComponentType { return cmp.Type }
func (cmp ContainerComponent) _lcmp()               {}
func (cmp ContainerComponent) _messagecmp()         {}

func (cmp CollapsibleComponent) _kind() ComponentType { return cmp.Type }
func (cmp CollapsibleComponent) _lcmp()               {}
func (cmp CollapsibleComponent) _messagecmp()         {}
func (cmp CollapsibleComponent) _containercmp()       {}

func (cmp LabelComponent) _kind() ComponentType { return cmp.Type }
func (cmp LabelComponent) _lcmp()               {}
func (cmp LabelComponent) _modalcmp()           {}

func (cmp FileUploadComponent) _kind() ComponentType { return cmp.Type }
func (cmp FileUploadComponent) _icmp()               {}
func (cmp FileUploadComponent) _lblcmp()             {}

func (cmp RadioGroupComponent) _kind() ComponentType { return cmp.Type }
func (cmp RadioGroupComponent) _icmp()               {}
func (cmp RadioGroupComponent) _lblcmp()             {}

func (cmp CheckboxGroupComponent) _kind() ComponentType { return cmp.Type }
func (cmp CheckboxGroupComponent) _icmp()               {}
func (cmp CheckboxGroupComponent) _lblcmp()             {}

func (cmp CheckboxComponent) _kind() ComponentType { return cmp.Type }
func (cmp CheckboxComponent) _icmp()               {}
func (cmp CheckboxComponent) _lblcmp()             {}

func (cmp ColorPickerComponent) _kind() ComponentType { return cmp.Type }
func (cmp ColorPickerComponent) _icmp()               {}
func (cmp ColorPickerComponent) _lblcmp()             {}

func (cmp OverflowMenuComponent) _kind() ComponentType { return cmp.Type }
func (cmp OverflowMenuComponent) _icmp()               {}
func (cmp OverflowMenuComponent) _arowcmp()            {}
func (cmp OverflowMenuComponent) _acmp()               {}

func (cmp MenuActionItemComponent) _kind() ComponentType { return cmp.Type }
func (cmp MenuActionItemComponent) _icmp()               {}
