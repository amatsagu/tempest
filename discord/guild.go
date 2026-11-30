package discord

// https://docs.discord.com/developers/resources/guild#guild-object-default-message-notification-level
type MessageNotificationLevel uint8

const (
	AllMessagesNotificationLevel MessageNotificationLevel = iota
	OnlyMentionsNotificationLevel
)

// https://docs.discord.com/developers/resources/guild#guild-object-explicit-content-filter-level
type ExplicitContentFilter uint8

const (
	DisabledContentFilter ExplicitContentFilter = iota
	MembersWithoutRolesContentFilter
	AllMembersContentFilter
)

// https://docs.discord.com/developers/resources/guild#guild-object-mfa-level
type MFALevel uint8

const (
	NoneMFALevel MFALevel = iota
	ElevatedMFALevel
)

// https://docs.discord.com/developers/resources/guild#guild-object-verification-level
type VerificationLevel uint8

const (
	NoneVerificationLevel VerificationLevel = iota
	LowVerificationLevel
	MediumVerificationLevel
	HighVerificationLevel
	VeryHighVerificationLevel
)

// https://docs.discord.com/developers/resources/guild#guild-object-guild-nsfw-level
type NSFWLevel uint8

const (
	DefaultNSFWLevel NSFWLevel = iota
	ExplicitNSFWLevel
	SafeNSFWLevel
	AgeRestrictedNSFWLevel
)

// https://docs.discord.com/developers/resources/guild#guild-object-system-channel-flags
type SystemChannelFlags = BitSet

const (
	SuppressJoinNotificationsSystemFlag SystemChannelFlags = 1 << iota
	SuppressPremiumSubscriptionsSystemFlag
	SuppressGuildReminderNotificationsSystemFlag
	SuppressJoinNotificationRepliesSystemFlag
	SuppressRoleSubscriptionPurchaseNotificationsSystemFlag
	SuppressRoleSubscriptionPurchaseNotificationRepliesSystemFlag
)

// https://docs.discord.com/developers/resources/guild#guild-object-premium-tier
type PremiumTier uint8

const (
	NonePremiumTier PremiumTier = iota
	Boost1PremiumTier
	Boost2PremiumTier
	Boost3PremiumTier
)

// Guild contains the guild fields modeled by Tempest. Gateway-only and user-OAuth-only fields are omitted.
//
// https://docs.discord.com/developers/resources/guild#guild-object
type Guild struct {
	IncidentsData               *GuildIncidentsData      `json:"incidents_data,omitzero"`
	WelcomeScreen               *WelcomeScreen           `json:"welcome_screen,omitzero"`
	Description                 string                   `json:"description,omitzero"`
	BannerHash                  string                   `json:"banner,omitzero"` // Hash code used to access the guild's banner.
	VanityURL                   string                   `json:"vanity_url_code,omitzero"`
	DiscoverySplashHash         string                   `json:"discovery_splash,omitzero"`
	Name                        string                   `json:"name"`
	SplashHash                  string                   `json:"splash,omitzero"`
	IconHash                    string                   `json:"icon,omitzero"`
	PreferredLocale             string                   `json:"preferred_locale,omitzero"`
	Roles                       []Role                   `json:"roles,omitzero"`
	Stickers                    []Sticker                `json:"stickers,omitzero"`
	Features                    []string                 `json:"features,omitzero"`
	Emojis                      []Emoji                  `json:"emojis,omitzero"`
	SystemChannelID             ChannelID                `json:"system_channel_id,omitzero"`
	ID                          GuildID                  `json:"id"`
	RulesChannelID              ChannelID                `json:"rules_channel_id,omitzero"`
	WidgetChannelID             ChannelID                `json:"widget_channel_id,omitzero"`
	ApplicationID               AppID                    `json:"application_id,omitzero"`
	AFKChannelID                ChannelID                `json:"afk_channel_id,omitzero"`
	PublicUpdatesChannelID      ChannelID                `json:"public_updates_channel_id,omitzero"`
	SafetyAlertsChannelID       ChannelID                `json:"safety_alerts_channel_id,omitzero"`
	SystemChannelFlags          SystemChannelFlags       `json:"system_channel_flags,omitzero"`
	OwnerID                     UserID                   `json:"owner_id"`
	MaxMembers                  uint32                   `json:"max_members,omitzero"`
	MaxVideoChannelUsers        uint32                   `json:"max_video_channel_users,omitzero"`
	MaxStageVideoChannelUsers   uint32                   `json:"max_stage_video_channel_users,omitzero"`
	PremiumSubscriptionCount    uint32                   `json:"premium_subscription_count,omitzero"`
	MaxPresences                uint32                   `json:"max_presences,omitzero"`
	ApproximateMemberCount      uint32                   `json:"approximate_member_count,omitzero"`
	ApproximatePresenceCount    uint32                   `json:"approximate_presence_count,omitzero"`
	AFKChannelTimeout           uint32                   `json:"afk_timeout"`
	ExplicitContentFilter       ExplicitContentFilter    `json:"explicit_content_filter"`
	DefaultMessageNotifications MessageNotificationLevel `json:"default_message_notifications"`
	NSFWLevel                   NSFWLevel                `json:"nsfw_level"`
	VerificationLevel           VerificationLevel        `json:"verification_level"`
	PremiumTier                 PremiumTier              `json:"premium_tier"`
	MFALevel                    MFALevel                 `json:"mfa_level"`
	WidgetEnabled               bool                     `json:"widget_enabled,omitzero"`
	PremiumProgressBarEnabled   bool                     `json:"premium_progress_bar_enabled,omitzero"`
}

// Returns a direct url to guild icon. It'll return empty string if there's no custom icon.
func (guild *Guild) IconURL() string {
	return cdnAssetURL("icons", guild.ID.Snowflake, guild.IconHash, "", true)
}

// Returns a direct url to guild splash background. It'll return empty string if there's no custom splash bg.
func (guild *Guild) SplashURL() string {
	return cdnAssetURL("splashes", guild.ID.Snowflake, guild.SplashHash, "", false)
}

// Returns a direct url to guild discovery splash background. It'll return empty string if there's no discovery splash bg.
func (guild *Guild) DiscoverySplashURL() string {
	return cdnAssetURL("discovery-splashes", guild.ID.Snowflake, guild.DiscoverySplashHash, "", false)
}

// Returns a direct url to guild banner. It'll return empty string if there's no custom banner.
func (guild *Guild) BannerURL() string {
	return cdnAssetURL("banners", guild.ID.Snowflake, guild.BannerHash, "", true)
}
