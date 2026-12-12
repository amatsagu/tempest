package discord

import (
	"encoding/json/jsontext"
)

func (msg *Message) UnmarshalJSON(data []byte) error {
	return unmarshalWithCache(data, msg.unmarshalCached)
}

func (msg *Message) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return msg.unmarshalCached(dec, nil)
}

func (msg *Message) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*msg = Message{}
		}
		return err
	}

	*msg = Message{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "message_snapshots":
			err = readJSONSlice(&msg.MessageSnapshots, dec, func(v *MessageSnapshot, d *jsontext.Decoder) error {
				return v.unmarshalCached(d, cache)
			})
		case "message_reference":
			err = readJSONPtr(&msg.MessageReference, dec, (*MessageReference).UnmarshalJSONFrom)
		case "interaction_metadata":
			err = readJSONPtr(&msg.InteractionMetadata, dec, func(v *MessageInteractionMetadata, d *jsontext.Decoder) error {
				return v.unmarshalCached(d, cache)
			})
		case "role_subscription_data":
			err = readJSONPtr(&msg.RoleSubscriptionData, dec, (*MessageRoleSubscriptionData).UnmarshalJSONFrom)
		case "shared_client_theme":
			err = readJSONPtr(&msg.SharedClientTheme, dec, (*CustomClientTheme).UnmarshalJSONFrom)
		case "poll":
			err = readJSONPtr(&msg.Poll, dec, (*Poll).UnmarshalJSONFrom)
		case "call":
			err = readJSONPtr(&msg.Call, dec, (*MessageCall).UnmarshalJSONFrom)
		case "activity":
			err = readJSONPtr(&msg.Activity, dec, (*MessageActivity).UnmarshalJSONFrom)
		case "application":
			err = readJSONPtr(&msg.Application, dec, func(v *PartialApplication, d *jsontext.Decoder) error {
				return v.unmarshalCached(d, cache)
			})
		case "interaction":
			err = readJSONPtr(&msg.Interaction, dec, func(v *MessageInteraction, d *jsontext.Decoder) error {
				return v.unmarshalCached(d, cache)
			})
		case "thread":
			err = readJSONPtr(&msg.Thread, dec, func(v *PartialChannel, d *jsontext.Decoder) error {
				return v.unmarshalCached(d, cache)
			})
		case "member":
			err = readJSONPtr(&msg.Member, dec, func(v *Member, d *jsontext.Decoder) error {
				return v.unmarshalCached(d, cache)
			})
		case "resolved":
			err = decodeResolvedPtr(&msg.Resolved, dec, cache)
		case "author":
			err = readJSONPtr(&msg.Author, dec, func(v *User, d *jsontext.Decoder) error {
				return v.unmarshalCached(d, cache)
			})
		case "timestamp":
			err = readJSONTimePtr(&msg.Timestamp, dec)
		case "edited_timestamp":
			err = readJSONTimePtr(&msg.EditedTimestamp, dec)
		case "referenced_message":
			err = readJSONPtr(&msg.ReferencedMessage, dec, func(v *Message, d *jsontext.Decoder) error {
				return v.unmarshalCached(d, cache)
			})
		case "content":
			msg.Content, err = readJSONStringCached(dec, cache)
		case "nonce":
			err = msg.Nonce.UnmarshalJSONFrom(dec)
		case "attachments":
			err = readJSONSlice(&msg.Attachments, dec, func(v *Attachment, d *jsontext.Decoder) error {
				return v.unmarshalCached(d, cache)
			})
		case "mentions":
			err = readJSONSlice(&msg.Mentions, dec, func(v *User, d *jsontext.Decoder) error {
				return v.unmarshalCached(d, cache)
			})
		case "mention_roles":
			err = readRoleIDSlice(&msg.MentionRoles, dec)
		case "mention_channels":
			err = readJSONSlice(&msg.MentionChannels, dec, (*ChannelMention).UnmarshalJSONFrom)
		case "embeds":
			err = readJSONSlice(&msg.Embeds, dec, (*Embed).UnmarshalJSONFrom)
		case "sticker_items":
			err = readJSONSlice(&msg.StickerItems, dec, (*StickerItem).UnmarshalJSONFrom)
		case "stickers":
			err = readJSONSlice(&msg.Stickers, dec, func(v *Sticker, d *jsontext.Decoder) error {
				return v.unmarshalCached(d, cache)
			})
		case "reactions":
			err = readJSONSlice(&msg.Reactions, dec, func(v *Reaction, d *jsontext.Decoder) error {
				return v.unmarshalCached(d, cache)
			})
		case "components":
			var list componentSlice[MessageComponent]
			if err = list.UnmarshalJSONFrom(dec); err == nil {
				msg.Components = []MessageComponent(list)
			}
		case "webhook_id":
			err = msg.WebhookID.UnmarshalJSONFrom(dec)
		case "application_id":
			err = msg.ApplicationID.UnmarshalJSONFrom(dec)
		case "guild_id":
			err = msg.GuildID.UnmarshalJSONFrom(dec)
		case "flags":
			msg.Flags, err = readJSONBitSet(dec)
		case "channel_id":
			err = msg.ChannelID.UnmarshalJSONFrom(dec)
		case "id":
			err = msg.ID.UnmarshalJSONFrom(dec)
		case "position":
			msg.Position, err = readJSONUint32(dec)
		case "type":
			var msgType uint8
			msgType, err = readJSONUint8(dec)
			msg.Type = MessageType(msgType)
		case "mention_everyone":
			msg.MentionEveryone, err = readJSONBool(dec)
		case "tts":
			msg.TTS, err = readJSONBool(dec)
		case "pinned":
			msg.Pinned, err = readJSONBool(dec)
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func (ref *MessageReference) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*ref = MessageReference{}
		}
		return err
	}

	*ref = MessageReference{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "fail_if_not_exists":
			err = readJSONBoolPtr(&ref.FailIfNotExists, dec)
		case "message_id":
			err = ref.MessageID.UnmarshalJSONFrom(dec)
		case "channel_id":
			err = ref.ChannelID.UnmarshalJSONFrom(dec)
		case "guild_id":
			err = ref.GuildID.UnmarshalJSONFrom(dec)
		case "type":
			var v uint8
			v, err = readJSONUint8(dec)
			ref.Type = MessageReferenceType(v)
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func (s *MessageSnapshot) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*s = MessageSnapshot{}
		}
		return err
	}

	*s = MessageSnapshot{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "message":
			err = readJSONPtr(&s.Message, dec, func(v *Message, d *jsontext.Decoder) error {
				return v.unmarshalCached(d, cache)
			})
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func (m *MessageInteractionMetadata) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*m = MessageInteractionMetadata{}
		}
		return err
	}

	*m = MessageInteractionMetadata{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "triggering_interaction_metadata":
			err = readJSONPtr(&m.TriggeringInteractionMetadata, dec, func(v *MessageInteractionMetadata, d *jsontext.Decoder) error {
				return v.unmarshalCached(d, cache)
			})
		case "target_user":
			err = readJSONPtr(&m.TargetUser, dec, func(v *User, d *jsontext.Decoder) error {
				return v.unmarshalCached(d, cache)
			})
		case "authorizing_integration_owners":
			err = unmarshalIntegrationOwners(&m.AuthorizingIntegrationOwners, dec)
		case "user":
			err = m.User.unmarshalCached(dec, cache)
		case "id":
			err = m.ID.UnmarshalJSONFrom(dec)
		case "target_message_id":
			err = m.TargetMessageID.UnmarshalJSONFrom(dec)
		case "original_response_message_id":
			err = m.OriginalResponseMessageID.UnmarshalJSONFrom(dec)
		case "interacted_message_id":
			err = m.InteractedMessageID.UnmarshalJSONFrom(dec)
		case "type":
			var v uint8
			v, err = readJSONUint8(dec)
			m.Type = InteractionType(v)
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func (m *MessageInteraction) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*m = MessageInteraction{}
		}
		return err
	}

	*m = MessageInteraction{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "member":
			err = readJSONPtr(&m.Member, dec, func(v *Member, d *jsontext.Decoder) error {
				return v.unmarshalCached(d, cache)
			})
		case "name":
			m.Name, err = readJSONStringCached(dec, cache)
		case "user":
			err = m.User.unmarshalCached(dec, cache)
		case "id":
			err = m.ID.UnmarshalJSONFrom(dec)
		case "type":
			var v uint8
			v, err = readJSONUint8(dec)
			m.Type = InteractionType(v)
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func (a *Attachment) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*a = Attachment{}
		}
		return err
	}

	*a = Attachment{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "application":
			err = readJSONPtr(&a.Application, dec, func(v *PartialApplication, d *jsontext.Decoder) error {
				return v.unmarshalCached(d, cache)
			})
		case "clip_created_at":
			err = readJSONTimePtr(&a.ClipCreatedAt, dec)
		case "url":
			a.URL, err = readJSONStringCached(dec, cache)
		case "waveform":
			a.Waveform, err = readJSONStringCached(dec, cache)
		case "title":
			a.Title, err = readJSONStringCached(dec, cache)
		case "description":
			a.Description, err = readJSONStringCached(dec, cache)
		case "content_type":
			a.ContentType, err = readJSONStringCached(dec, cache)
		case "proxy_url":
			a.ProxyURL, err = readJSONStringCached(dec, cache)
		case "placeholder":
			a.Placeholder, err = readJSONStringCached(dec, cache)
		case "filename":
			a.FileName, err = readJSONStringCached(dec, cache)
		case "clip_participants":
			err = readJSONSlice(&a.ClipParticipants, dec, func(v *User, d *jsontext.Decoder) error {
				return v.unmarshalCached(d, cache)
			})
		case "id":
			err = a.ID.UnmarshalJSONFrom(dec)
		case "size":
			a.Size, err = readJSONUint64(dec, ^uint64(0), "uint64 overflow")
		case "flags":
			a.Flags, err = readJSONBitSet(dec)
		case "duration_secs":
			a.DurationSecs, err = readJSONFloat64(dec)
		case "height":
			a.Height, err = readJSONUint32(dec)
		case "width":
			a.Width, err = readJSONUint32(dec)
		case "placeholder_version":
			a.PlaceholderVersion, err = readJSONUint32(dec)
		case "ephemeral":
			a.Ephemeral, err = readJSONBool(dec)
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func (r *ReactionCountDetails) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*r = ReactionCountDetails{}
		}
		return err
	}

	*r = ReactionCountDetails{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "burst":
			r.Burst, err = readJSONUint32(dec)
		case "normal":
			r.Normal, err = readJSONUint32(dec)
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func (r *Reaction) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*r = Reaction{}
		}
		return err
	}

	*r = Reaction{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "burst_colors":
			err = readJSONStringSlice(&r.BurstColors, dec)
		case "emoji":
			err = r.Emoji.unmarshalCached(dec, cache)
		case "count_details":
			err = r.CountDetails.UnmarshalJSONFrom(dec)
		case "count":
			r.Count, err = readJSONUint32(dec)
		case "me":
			r.Me, err = readJSONBool(dec)
		case "me_burst":
			r.MeBurst, err = readJSONBool(dec)
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func (e *Emoji) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return e.unmarshalCached(dec, nil)
}

func (e *Emoji) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*e = Emoji{}
		}
		return err
	}

	*e = Emoji{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "user":
			err = readJSONPtr(&e.User, dec, func(v *User, d *jsontext.Decoder) error {
				return v.unmarshalCached(d, cache)
			})
		case "name":
			e.Name, err = readJSONStringCached(dec, cache)
		case "roles":
			err = readRoleIDSlice(&e.Roles, dec)
		case "id":
			err = e.ID.UnmarshalJSONFrom(dec)
		case "require_colons":
			e.RequireColons, err = readJSONBool(dec)
		case "managed":
			e.Managed, err = readJSONBool(dec)
		case "animated":
			e.Animated, err = readJSONBool(dec)
		case "available":
			e.Available, err = readJSONBool(dec)
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func (s *StickerItem) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*s = StickerItem{}
		}
		return err
	}

	*s = StickerItem{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "name":
			s.Name, err = readJSONString(dec)
		case "id":
			err = s.ID.UnmarshalJSONFrom(dec)
		case "format_type":
			var v uint8
			v, err = readJSONUint8(dec)
			s.FormatType = StickerFormatType(v)
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func (s *Sticker) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*s = Sticker{}
		}
		return err
	}

	*s = Sticker{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "user":
			err = readJSONPtr(&s.User, dec, func(v *User, d *jsontext.Decoder) error {
				return v.unmarshalCached(d, cache)
			})
		case "name":
			s.Name, err = readJSONStringCached(dec, cache)
		case "tags":
			s.Tags, err = readJSONStringCached(dec, cache)
		case "description":
			s.Description, err = readJSONStringCached(dec, cache)
		case "id":
			err = s.ID.UnmarshalJSONFrom(dec)
		case "pack_id":
			err = s.PackID.UnmarshalJSONFrom(dec)
		case "guild_id":
			err = s.GuildID.UnmarshalJSONFrom(dec)
		case "sort_value":
			s.SortValue, err = readJSONInt32(dec)
		case "type":
			var v uint8
			v, err = readJSONUint8(dec)
			s.Type = StickerType(v)
		case "format_type":
			var v uint8
			v, err = readJSONUint8(dec)
			s.FormatType = StickerFormatType(v)
		case "available":
			s.Available, err = readJSONBool(dec)
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func (c *ChannelMention) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*c = ChannelMention{}
		}
		return err
	}

	*c = ChannelMention{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "name":
			c.Name, err = readJSONString(dec)
		case "id":
			err = c.ID.UnmarshalJSONFrom(dec)
		case "guild_id":
			err = c.GuildID.UnmarshalJSONFrom(dec)
		case "type":
			var v uint8
			v, err = readJSONUint8(dec)
			c.Type = ChannelType(v)
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func (p *Poll) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*p = Poll{}
		}
		return err
	}

	*p = Poll{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "expiry":
			err = readJSONTimePtr(&p.Expiry, dec)
		case "results":
			err = readJSONPtr(&p.Results, dec, (*PollResult).UnmarshalJSONFrom)
		case "question":
			err = p.Question.UnmarshalJSONFrom(dec)
		case "answers":
			err = readJSONSlice(&p.Answers, dec, (*PollAnswer).UnmarshalJSONFrom)
		case "duration":
			p.Duration, err = readJSONUint16(dec)
		case "allow_multiselect":
			p.Multiselect, err = readJSONBool(dec)
		case "layout_type":
			var v uint8
			v, err = readJSONUint8(dec)
			p.LayoutType = PollLayoutType(v)
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func (m *PollMedia) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*m = PollMedia{}
		}
		return err
	}

	*m = PollMedia{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "emoji":
			err = readJSONPtr(&m.Emoji, dec, (*Emoji).UnmarshalJSONFrom)
		case "text":
			m.Text, err = readJSONString(dec)
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func (a *PollAnswer) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*a = PollAnswer{}
		}
		return err
	}

	*a = PollAnswer{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "poll_media":
			err = a.PollMedia.UnmarshalJSONFrom(dec)
		case "answer_id":
			a.AnswerID, err = readJSONUint32(dec)
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func (r *PollResult) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*r = PollResult{}
		}
		return err
	}

	*r = PollResult{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "answer_counts":
			err = readJSONSlice(&r.AnswerCounts, dec, (*PollAnswerCounts).UnmarshalJSONFrom)
		case "is_finalized":
			r.Finalized, err = readJSONBool(dec)
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func (c *PollAnswerCounts) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*c = PollAnswerCounts{}
		}
		return err
	}

	*c = PollAnswerCounts{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "id":
			c.ID, err = readJSONUint32(dec)
		case "count":
			c.Count, err = readJSONUint32(dec)
		case "me_voted":
			c.MeVoted, err = readJSONBool(dec)
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func (a *MessageActivity) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*a = MessageActivity{}
		}
		return err
	}

	*a = MessageActivity{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "party_id":
			a.PartyID, err = readJSONString(dec)
		case "type":
			var v uint8
			v, err = readJSONUint8(dec)
			a.Type = MessageActivityType(v)
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func (c *MessageCall) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*c = MessageCall{}
		}
		return err
	}

	*c = MessageCall{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "ended_timestamp":
			err = readJSONTimePtr(&c.EndedTimestamp, dec)
		case "participants":
			err = readJSONSlice(&c.Participants, dec, func(v *UserID, d *jsontext.Decoder) error {
				return v.UnmarshalJSONFrom(d)
			})
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func (r *MessageRoleSubscriptionData) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*r = MessageRoleSubscriptionData{}
		}
		return err
	}

	*r = MessageRoleSubscriptionData{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "tier_name":
			r.TierName, err = readJSONString(dec)
		case "role_subscription_listing_id":
			err = r.RoleSubscriptionListingID.UnmarshalJSONFrom(dec)
		case "total_months_subscribed":
			r.TotalMonthsSubscribed, err = readJSONUint32(dec)
		case "is_renewal":
			r.IsRenewal, err = readJSONBool(dec)
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func (t *CustomClientTheme) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*t = CustomClientTheme{}
		}
		return err
	}

	*t = CustomClientTheme{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "base_theme":
			err = readJSONPtr(&t.BaseTheme, dec, func(v *CustomClientThemeBase, d *jsontext.Decoder) error {
				u, err := readJSONUint8(d)
				if err != nil {
					return err
				}
				*v = CustomClientThemeBase(u)
				return nil
			})
		case "colors":
			err = readJSONStringSlice(&t.Colors, dec)
		case "gradient_angle":
			t.GradientAngle, err = readJSONUint16(dec)
		case "base_mix":
			t.BaseMix, err = readJSONUint8(dec)
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func (a *PartialApplication) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*a = PartialApplication{}
		}
		return err
	}

	*a = PartialApplication{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "bot":
			err = readJSONPtr(&a.Bot, dec, func(v *User, d *jsontext.Decoder) error {
				return v.unmarshalCached(d, cache)
			})
		case "name":
			a.Name, err = readJSONStringCached(dec, cache)
		case "icon":
			a.IconHash, err = readJSONStringCached(dec, cache)
		case "description":
			a.Description, err = readJSONStringCached(dec, cache)
		case "cover_image":
			a.CoverImageHash, err = readJSONStringCached(dec, cache)
		case "flags_new":
			a.FlagsNew, err = readJSONStringCached(dec, cache)
		case "id":
			err = a.ID.UnmarshalJSONFrom(dec)
		case "primary_sku_id":
			err = a.PrimarySkuID.UnmarshalJSONFrom(dec)
		case "flags":
			a.Flags, err = readJSONBitSet(dec)
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}
