package discord

import "time"

// https://docs.discord.com/developers/resources/application#application-object
// PartialApplication is the subset embedded in message and attachment objects.
type PartialApplication struct {
	Bot            *User            `json:"bot,omitzero"`
	Name           string           `json:"name"`
	IconHash       string           `json:"icon,omitzero"`
	Description    string           `json:"description"`
	CoverImageHash string           `json:"cover_image,omitzero"`
	FlagsNew       string           `json:"flags_new,omitzero"`
	ID             AppID            `json:"id"`
	PrimarySkuID   SkuID            `json:"primary_sku_id,omitzero"`
	Flags          ApplicationFlags `json:"flags,omitzero"`
}

// https://docs.discord.com/developers/resources/application#application-object-application-flags
type ApplicationFlags = BitSet

const (
	ApplicationAutoModerationRuleCreateBadgeFlag ApplicationFlags = 1 << 6
	GatewayPresenceFlag                          ApplicationFlags = 1 << 12
	GatewayPresenceLimitedFlag                   ApplicationFlags = 1 << 13
	GatewayGuildMembersFlag                      ApplicationFlags = 1 << 14
	GatewayGuildMembersLimitedFlag               ApplicationFlags = 1 << 15
	VerificationPendingGuildLimitFlag            ApplicationFlags = 1 << 16
	EmbeddedApplicationFlag                      ApplicationFlags = 1 << 17
	GatewayMessageContentFlag                    ApplicationFlags = 1 << 18
	GatewayMessageContentLimitedFlag             ApplicationFlags = 1 << 19
	ApplicationCommandBadgeFlag                  ApplicationFlags = 1 << 23
)

// https://docs.discord.com/developers/resources/guild#incidents-data-object
type GuildIncidentsData struct {
	InvitesDisabledUntil *time.Time `json:"invites_disabled_until,omitzero"`
	DMsDisabledUntil     *time.Time `json:"dms_disabled_until,omitzero"`
	DMSpamDetectedAt     *time.Time `json:"dm_spam_detected_at,omitzero"`
	RaidDetectedAt       *time.Time `json:"raid_detected_at,omitzero"`
}

// https://docs.discord.com/developers/resources/guild#welcome-screen-object
type WelcomeScreen struct {
	Description     string                 `json:"description,omitzero"`
	WelcomeChannels []WelcomeScreenChannel `json:"welcome_channels"`
}

// https://docs.discord.com/developers/resources/guild#welcome-screen-object-welcome-screen-channel-structure
type WelcomeScreenChannel struct {
	Description string    `json:"description"`
	EmojiName   string    `json:"emoji_name,omitzero"`
	ChannelID   ChannelID `json:"channel_id"`
	EmojiID     EmojiID   `json:"emoji_id,omitzero"`
}

// https://docs.discord.com/developers/resources/channel#thread-metadata-object
type ThreadMetadata struct {
	ArchiveTimestamp    *time.Time `json:"archive_timestamp"`
	CreateTimestamp     *time.Time `json:"create_timestamp,omitzero"`
	AutoArchiveDuration uint16     `json:"auto_archive_duration"`
	Archived            bool       `json:"archived"`
	Locked              bool       `json:"locked"`
	Invitable           bool       `json:"invitable,omitzero"`
}

// https://docs.discord.com/developers/resources/channel#channel-object-channel-flags
type ChannelFlags = BitSet

const (
	PinnedChannelFlag                   ChannelFlags = 1 << 1
	RequireTagChannelFlag               ChannelFlags = 1 << 4
	HideMediaDownloadOptionsChannelFlag ChannelFlags = 1 << 15
	ObfuscatedChannelFlag               ChannelFlags = 1 << 17
	SpoilerChannelFlag                  ChannelFlags = 1 << 21
)

// https://docs.discord.com/developers/resources/channel#channel-object-video-quality-modes
type ChannelVideoQualityMode uint8

const (
	AutoChannelVideoQualityMode ChannelVideoQualityMode = iota + 1
	FullChannelVideoQualityMode
)

// https://docs.discord.com/developers/resources/channel#thread-member-object
type ThreadMember struct {
	JoinTimestamp time.Time `json:"join_timestamp"`
	Member        *Member   `json:"member,omitzero"`
	ID            ChannelID `json:"id,omitzero"`
	UserID        UserID    `json:"user_id,omitzero"`
	Flags         BitSet    `json:"flags"`
}

// https://docs.discord.com/developers/resources/message#message-object-message-activity-structure
type MessageActivity struct {
	PartyID string              `json:"party_id,omitzero"`
	Type    MessageActivityType `json:"type"`
}

// https://docs.discord.com/developers/resources/message#message-object-message-activity-types
type MessageActivityType uint8

const (
	JoinMessageActivityType MessageActivityType = iota + 1
	SpectateMessageActivityType
	ListenMessageActivityType
	_
	JoinRequestMessageActivityType
	StreamRequestMessageActivityType
)

// https://docs.discord.com/developers/resources/message#message-call-object
type MessageCall struct {
	EndedTimestamp *time.Time `json:"ended_timestamp,omitzero"`
	Participants   []UserID   `json:"participants"`
}

// https://docs.discord.com/developers/resources/message#role-subscription-data-object
type MessageRoleSubscriptionData struct {
	TierName                  string `json:"tier_name"`
	RoleSubscriptionListingID SkuID  `json:"role_subscription_listing_id"`
	TotalMonthsSubscribed     uint32 `json:"total_months_subscribed"`
	IsRenewal                 bool   `json:"is_renewal"`
}

// https://docs.discord.com/developers/resources/message#message-snapshot-object
type MessageSnapshot struct {
	Message *Message `json:"message"`
}

// https://docs.discord.com/developers/resources/message#shared-client-theme-object
type CustomClientTheme struct {
	BaseTheme     *CustomClientThemeBase `json:"base_theme,omitzero"`
	Colors        []string               `json:"colors"`
	GradientAngle uint16                 `json:"gradient_angle"`
	BaseMix       uint8                  `json:"base_mix"`
}

// https://docs.discord.com/developers/resources/message#base-theme-types
type CustomClientThemeBase uint8

const (
	UnsetCustomClientThemeBase CustomClientThemeBase = iota
	DarkCustomClientThemeBase
	LightCustomClientThemeBase
	DarkerCustomClientThemeBase
	MidnightCustomClientThemeBase
)
