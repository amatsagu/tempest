package discord

// https://docs.discord.com/developers/interactions/application-commands#application-command-object-application-command-types
type CommandType uint8

const (
	ChatInputCommandType         CommandType = iota + 1 // Slash command (default option)
	UserCommandType                                     // Mounted to user/member profile
	MessageCommandType                                  // Mounted to text message
	PrimaryEntryPointCommandType                        // An UI-based command that represents the primary way to invoke an app's Activity
)

// https://docs.discord.com/developers/interactions/application-commands#application-command-object-application-command-option-type
type OptionType uint8

const (
	SubCommandOptionType OptionType = iota + 1
	SubCommandGroupOptionType
	StringOptionType
	IntegerOptionType
	BooleanOptionType
	UserOptionType
	ChannelOptionType
	RoleOptionType
	MentionableOptionType
	NumberOptionType
	AttachmentOptionType
)

// https://docs.discord.com/developers/resources/application#application-object-application-integration-types
type ApplicationIntegrationType uint8

const (
	GuildInstall ApplicationIntegrationType = iota
	UserInstall
)

// https://docs.discord.com/developers/interactions/application-commands#application-command-object-entry-point-command-handler-types
type CommandHandlerType uint8

const (
	AppCommandHandler CommandHandlerType = iota + 1
	DiscordLaunchActivityCommandHandler
)

// https://docs.discord.com/developers/reference#locales
type Language string

const (
	DanishLanguage        Language = "da"
	GermanLanguage        Language = "de"
	EnglishUKLanguage     Language = "en-GB"
	EnglishUSLanguage     Language = "en-US"
	SpanishLanguage       Language = "es-ES"
	FrenchLanguage        Language = "fr"
	CroatianLanguage      Language = "hr"
	ItalianLanguage       Language = "it"
	LithuanianLanguage    Language = "lt"
	HungarianLanguage     Language = "hu"
	DutchLanguage         Language = "nl"
	NorwegianLanguage     Language = "no"
	PolishLanguage        Language = "pl"
	PortugueseBRLanguage  Language = "pt-BR"
	RomanianLanguage      Language = "ro"
	FinnishLanguage       Language = "fi"
	SwedishLanguage       Language = "sv-SE"
	VietnameseLanguage    Language = "vi"
	TurkishLanguage       Language = "tr"
	CzechLanguage         Language = "cs"
	GreekLanguage         Language = "el"
	BulgarianLanguage     Language = "bg"
	RussianLanguage       Language = "ru"
	UkrainianLanguage     Language = "uk"
	HindiLanguage         Language = "hi"
	ThaiLanguage          Language = "th"
	ChineseChinaLanguage  Language = "zh-CN"
	JapaneseLanguage      Language = "ja"
	ChineseTaiwanLanguage Language = "zh-TW"
	KoreanLanguage        Language = "ko"
)

// https://docs.discord.com/developers/interactions/application-commands#application-command-object-application-command-structure
type Command struct {
	DMPermission             *bool                        `json:"dm_permission,omitzero"` // Deprecated: use Contexts instead.
	NameLocalizations        map[Language]string          `json:"name_localizations,omitzero"`
	DescriptionLocalizations map[Language]string          `json:"description_localizations,omitzero"`
	DefaultPermission        *bool                        `json:"default_permission,omitzero"` // Deprecated by Discord.
	Description              string                       `json:"description,omitzero"`
	Name                     string                       `json:"name"`
	Options                  []CommandOption              `json:"options,omitzero"`
	Contexts                 []InteractionContextType     `json:"contexts,omitzero"` // Interaction contexts where the command can be used.
	IntegrationTypes         []ApplicationIntegrationType `json:"integration_types,omitzero"`
	GuildID                  GuildID                      `json:"guild_id,omitzero"`
	ID                       CommandID                    `json:"-"`                                          // Server-assigned; not sent when registering commands.
	RequiredUserPermissions  PermissionFlags              `json:"default_member_permissions,string,omitzero"` // Required user permissions.
	Version                  Snowflake                    `json:"version,omitzero"`                           // Server-assigned version.
	ApplicationID            AppID                        `json:"application_id,omitzero"`
	NSFW                     bool                         `json:"nsfw,omitzero"`
	Handler                  CommandHandlerType           `json:"handler,omitzero"`
	Type                     CommandType                  `json:"type,omitzero"`
}

// https://docs.discord.com/developers/interactions/application-commands#application-command-object-application-command-option-structure
type CommandOption struct {
	MinValue                 *float64            `json:"min_value,omitzero"`
	NameLocalizations        map[Language]string `json:"name_localizations,omitzero"`
	MaxValue                 *float64            `json:"max_value,omitzero"`
	DescriptionLocalizations map[Language]string `json:"description_localizations,omitzero"`
	Description              string              `json:"description"`
	Name                     string              `json:"name"`
	Options                  []CommandOption     `json:"options,omitzero"`
	ChannelTypes             []ChannelType       `json:"channel_types,omitzero"`
	// Filters attachment choices by extension or the image, video, and audio groups (up to 10 entries).
	// See https://docs.discord.com/developers/reference#file-type-filtering.
	FileTypes    []string              `json:"file_types,omitzero"`
	Choices      []CommandOptionChoice `json:"choices,omitzero"`
	MinLength    uint16                `json:"min_length,omitzero"`
	MaxLength    uint16                `json:"max_length,omitzero"`
	Required     bool                  `json:"required,omitzero"`
	Type         OptionType            `json:"type"`
	AutoComplete bool                  `json:"autocomplete,omitzero"` // Required to be = true if you want to catch it later in auto complete handler.
}
