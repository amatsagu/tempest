package discord

import (
	json "encoding/json/v2"
	"testing"
)

func TestCurrentUserAndMemberFields(t *testing.T) {
	var user User
	err := json.Unmarshal([]byte(`{
		"id":"100",
		"username":"user",
		"discriminator":"0",
		"flags":131072,
		"public_flags":64,
		"collectibles":{"nameplate":{"sku_id":"200","asset":"nameplates/asset","label":"label","palette":"white"}},
		"primary_guild":{"identity_guild_id":"300","identity_enabled":true,"tag":"DEV","badge":"badge-hash"}
	}`), &user)
	if err != nil {
		t.Fatalf("unmarshal User: %v", err)
	}
	if user.Discriminator != "0" || user.Flags != 131072 || user.Collectibles == nil ||
		user.Collectibles.Nameplate == nil || user.Collectibles.Nameplate.SkuID.Snowflake != 200 ||
		user.PrimaryGuild == nil || user.PrimaryGuild.IdentityGuildID.Snowflake != 300 ||
		user.PrimaryGuild.IdentityEnabled == nil || !*user.PrimaryGuild.IdentityEnabled {
		t.Fatalf("User fields not decoded: %+v", user)
	}

	var member Member
	if err := json.Unmarshal([]byte(`{"collectibles":{"nameplate":{"sku_id":"201","asset":"asset","label":"name","palette":"berry"}}}`), &member); err != nil {
		t.Fatalf("unmarshal Member: %v", err)
	}
	if member.Collectibles == nil || member.Collectibles.Nameplate == nil ||
		member.Collectibles.Nameplate.SkuID.Snowflake != 201 {
		t.Fatalf("Member collectibles not decoded: %+v", member)
	}
}

func TestCurrentRoleFieldsAndNullableTagFlags(t *testing.T) {
	var role Role
	err := json.Unmarshal([]byte(`{
		"id":"101",
		"name":"Role",
		"color":16711680,
		"colors":{"primary_color":16711680,"secondary_color":null,"tertiary_color":null},
		"tags":{"premium_subscriber":null,"available_for_purchase":null,"guild_connections":null}
	}`), &role)
	if err != nil {
		t.Fatalf("unmarshal Role: %v", err)
	}
	if role.Color != 16711680 || role.Tags == nil || !role.Tags.PremiumSubscriber ||
		!role.Tags.AvailableForPurchase || !role.Tags.GuildConnections {
		t.Fatalf("Role fields not decoded: %+v", role)
	}
}

func TestCurrentMessageFields(t *testing.T) {
	var message Message
	err := json.Unmarshal([]byte(`{
		"id":"1",
		"channel_id":"2",
		"interaction":{
			"id":"3","type":2,"name":"old-command",
			"user":{"id":"4","username":"caller"}
		},
		"interaction_metadata":{
			"id":"5","type":2,"user":{"id":"6","username":"caller"},
			"authorizing_integration_owners":{"0":"7"},
			"original_response_message_id":"8",
			"target_message_id":"9"
		},
		"message_snapshots":[{"message":{"type":0,"content":"forwarded"}}],
		"role_subscription_data":{
			"role_subscription_listing_id":"10","tier_name":"Gold",
			"total_months_subscribed":2,"is_renewal":true
		},
		"shared_client_theme":{
			"colors":["5865F2"],"gradient_angle":30,"base_mix":50,"base_theme":1
		},
		"call":{"participants":["13"],"ended_timestamp":null},
		"activity":{"type":1,"party_id":"party"},
		"application":{"id":"14","name":"App","description":"Partial app"},
		"thread":{
			"id":"15","guild_id":"16","parent_id":"17","name":"thread","type":11,
			"permissions":"8","app_permissions":"16","flags":2,"position":3,
			"rate_limit_per_user":5,"topic":"topic","last_message_id":"18",
			"owner_id":"30","message_count":5,"member_count":6,"total_message_sent":8,
			"applied_tags":["31"],
			"last_pin_timestamp":null,"thread_metadata":{
				"archived":false,"auto_archive_duration":1440,
				"archive_timestamp":"2026-01-01T00:00:00Z","locked":false,"invitable":true
			},
			"member":{"id":"15","user_id":"32","join_timestamp":"2026-01-02T00:00:00Z","flags":1}
		},
		"stickers":[{"id":"19","name":"sticker","tags":"tag","type":1,"format_type":3}],
		"attachments":[{"id":"20","filename":"file.txt","size":1,"url":"https://example.test/file","proxy_url":"https://example.test/proxy","application":{"id":"21","name":"Clip app"}}],
		"embeds":[{
			"audio":{"url":"https://example.test/audio","description":"audio"},
			"components":[{"type":17,"components":[{"type":10,"content":"component embed"}]}]
		}]
	}`), &message)
	if err != nil {
		t.Fatalf("unmarshal Message: %v", err)
	}

	if message.Interaction == nil || message.Interaction.Name != "old-command" ||
		message.InteractionMetadata == nil || message.InteractionMetadata.OriginalResponseMessageID.Snowflake != 8 ||
		message.InteractionMetadata.AuthorizingIntegrationOwners[GuildInstall] != 7 {
		t.Fatalf("interaction metadata not decoded: %+v", message)
	}
	if len(message.MessageSnapshots) != 1 || message.MessageSnapshots[0].Message == nil ||
		message.MessageSnapshots[0].Message.Content != "forwarded" {
		t.Fatalf("message snapshot not decoded: %+v", message.MessageSnapshots)
	}
	if message.RoleSubscriptionData == nil || !message.RoleSubscriptionData.IsRenewal ||
		message.SharedClientTheme == nil || message.SharedClientTheme.BaseTheme == nil ||
		*message.SharedClientTheme.BaseTheme != DarkCustomClientThemeBase {
		t.Fatalf("message metadata fields not decoded: %+v", message)
	}
	if message.Thread == nil || message.Thread.AppPermissionFlags != 16 ||
		message.Thread.OwnerID.Snowflake != 30 || message.Thread.MessageCount != 5 ||
		message.Thread.MemberCount != 6 || message.Thread.TotalMessageSent != 8 ||
		len(message.Thread.AppliedTags) != 1 || message.Thread.ThreadMetadata == nil ||
		!message.Thread.ThreadMetadata.Invitable || message.Thread.Member == nil ||
		message.Thread.Member.UserID.Snowflake != 32 || message.Thread.Member.Flags != 1 {
		t.Fatalf("thread channel not decoded: %+v", message.Thread)
	}
	if len(message.Stickers) != 1 || message.Stickers[0].ID != 19 ||
		len(message.Attachments) != 1 || message.Attachments[0].Application == nil ||
		len(message.Embeds) != 1 || message.Embeds[0].Audio == nil ||
		len(message.Embeds[0].Components) != 1 {
		t.Fatalf("current message fields not decoded: %+v", message)
	}
}

func TestCurrentGuildAndEntitlementFields(t *testing.T) {
	var guild Guild
	err := json.Unmarshal([]byte(`{
		"id":"1","name":"Guild",
		"stickers":[{"id":"2","name":"sticker","tags":"tag","type":2,"format_type":1,"guild_id":"1","available":true}],
		"incidents_data":{"invites_disabled_until":null,"dms_disabled_until":"2026-01-02T00:00:00Z"},
		"welcome_screen":{"description":"Welcome","welcome_channels":[{"channel_id":"4","description":"Start here","emoji_id":"5","emoji_name":"wave"}]}
	}`), &guild)
	if err != nil {
		t.Fatalf("unmarshal Guild: %v", err)
	}
	if len(guild.Stickers) != 1 ||
		guild.IncidentsData == nil || guild.IncidentsData.DMsDisabledUntil == nil ||
		guild.WelcomeScreen == nil || len(guild.WelcomeScreen.WelcomeChannels) != 1 ||
		guild.WelcomeScreen.WelcomeChannels[0].ChannelID.Snowflake != 4 {
		t.Fatalf("Guild fields not decoded: %+v", guild)
	}

	var entitlement Entitlement
	err = json.Unmarshal([]byte(`{
		"id":"3","sku_id":"4","application_id":"5","type":8,
		"subscription_id":"8",
		"promotion_id":"9","gift_code_flags":2
	}`), &entitlement)
	if err != nil {
		t.Fatalf("unmarshal Entitlement: %v", err)
	}
	if entitlement.SubscriptionID.Snowflake != 8 || entitlement.PromotionID != 9 ||
		entitlement.GiftCodeFlags != 2 {
		t.Fatalf("Entitlement fields not decoded: %+v", entitlement)
	}
}

func TestCurrentUnfurledMediaFields(t *testing.T) {
	var media UnfurledMediaItem
	err := json.Unmarshal([]byte(`{
		"url":"attachment://clip.mp4","attachment_id":"2",
		"content_scan_metadata":{"flags":5}
	}`), &media)
	if err != nil {
		t.Fatalf("unmarshal UnfurledMediaItem: %v", err)
	}
	if media.AttachmentID.Snowflake != 2 ||
		media.ContentScanMetadata == nil || media.ContentScanMetadata.Flags != 5 {
		t.Fatalf("UnfurledMediaItem fields not decoded: %+v", media)
	}
}
