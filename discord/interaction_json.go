package discord

import (
	"bytes"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
)

func (itx *Interaction) UnmarshalJSON(data []byte) error {
	return unmarshalWithCache(data, itx.unmarshalCached)
}

func (itx *Interaction) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return itx.unmarshalCached(dec, nil)
}

func (itx *Interaction) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	return unmarshalInteractionObj(itx, dec, cache, func(d *jsontext.Decoder, _ *stringInternCache) error {
		if d.PeekKind() == 'n' {
			itx.Data = nil
			return d.SkipValue()
		}
		raw, err := d.ReadValue()
		if err != nil {
			return err
		}
		itx.Data = bytes.Clone(raw)
		return nil
	})
}

func (ci *CommandInteraction) UnmarshalJSON(data []byte) error {
	return unmarshalWithCache(data, ci.unmarshalCached)
}

func (ci *CommandInteraction) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return ci.unmarshalCached(dec, nil)
}

func (ci *CommandInteraction) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	ci.Data = CommandInteractionData{}
	return unmarshalInteractionObj(&ci.Interaction, dec, cache, ci.Data.unmarshalCached)
}

func (ci *ComponentInteraction) UnmarshalJSON(data []byte) error {
	return unmarshalWithCache(data, ci.unmarshalCached)
}

func (ci *ComponentInteraction) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return ci.unmarshalCached(dec, nil)
}

func (ci *ComponentInteraction) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	ci.Data = ComponentInteractionData{}
	return unmarshalInteractionObj(&ci.Interaction, dec, cache, ci.Data.unmarshalCached)
}

func (mi *ModalInteraction) UnmarshalJSON(data []byte) error {
	return unmarshalWithCache(data, mi.unmarshalCached)
}

func (mi *ModalInteraction) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return mi.unmarshalCached(dec, nil)
}

func (mi *ModalInteraction) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	mi.Data = ModalInteractionData{}
	return unmarshalInteractionObj(&mi.Interaction, dec, cache, mi.Data.unmarshalCached)
}

func unmarshalInteractionObj(base *Interaction, dec *jsontext.Decoder, cache *stringInternCache, onData func(*jsontext.Decoder, *stringInternCache) error) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*base = Interaction{}
		}
		return err
	}

	*base = Interaction{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		if string(key) == "data" {
			err = onData(dec, cache)
		} else {
			var handled bool
			handled, err = unmarshalInteractionField(base, key, dec, cache)
			if !handled {
				err = dec.SkipValue()
			}
		}
		if err != nil {
			return err
		}
	}

	_, err = dec.ReadToken()
	return err
}

func unmarshalInteractionField(base *Interaction, key []byte, dec *jsontext.Decoder, cache *stringInternCache) (bool, error) {
	switch string(key) {
	case "id":
		return true, base.ID.UnmarshalJSONFrom(dec)
	case "application_id":
		return true, base.ApplicationID.UnmarshalJSONFrom(dec)
	case "guild_id":
		return true, base.GuildID.UnmarshalJSONFrom(dec)
	case "channel_id":
		return true, base.ChannelID.UnmarshalJSONFrom(dec)
	case "type":
		v, err := readJSONUint8(dec)
		base.Type = InteractionType(v)
		return true, err
	case "context":
		v, err := readJSONUint16(dec)
		base.Context = InteractionContextType(v)
		return true, err
	case "app_permissions":
		var err error
		base.PermissionFlags, err = readStringBitSet(dec)
		return true, err
	case "attachment_size_limit":
		var err error
		base.AttachmentSizeLimit, err = readJSONUint64(dec, ^uint64(0), "uint64 overflow")
		return true, err
	case "token":
		var err error
		base.Token, err = readJSONStringCached(dec, cache)
		return true, err
	case "locale":
		s, err := readJSONStringCached(dec, cache)
		base.Locale = Language(s)
		return true, err
	case "guild_locale":
		var err error
		base.GuildLocale, err = readJSONStringCached(dec, cache)
		return true, err
	case "member":
		if dec.PeekKind() == 'n' {
			base.Member = nil
			return true, dec.SkipValue()
		}
		m := new(Member)
		if err := m.unmarshalCached(dec, cache); err != nil {
			return true, err
		}
		base.Member = m
		return true, nil
	case "user":
		if dec.PeekKind() == 'n' {
			base.User = nil
			return true, dec.SkipValue()
		}
		u := new(User)
		if err := u.unmarshalCached(dec, cache); err != nil {
			return true, err
		}
		base.User = u
		return true, nil
	case "authorizing_integration_owners":
		return true, unmarshalIntegrationOwners(&base.AuthorizingIntegrationOwners, dec)
	case "entitlements":
		return true, json.UnmarshalDecode(dec, &base.Entitlements)
	default:
		return false, nil
	}
}

func unmarshalIntegrationOwners(dst *map[ApplicationIntegrationType]Snowflake, dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*dst = nil
		}
		return err
	}

	if dec.PeekKind() == '}' {
		_, err := dec.ReadToken()
		return err
	}

	m := make(map[ApplicationIntegrationType]Snowflake, 2)
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		v, ok := parseUint64Bytes(key)
		if !ok || v > 255 {
			return errors.New("invalid application integration type key")
		}

		var sf Snowflake
		if err := sf.UnmarshalJSONFrom(dec); err != nil {
			return err
		}
		m[ApplicationIntegrationType(v)] = sf
	}

	_, err = dec.ReadToken()
	*dst = m
	return err
}

func (cid *CommandInteractionData) UnmarshalJSON(data []byte) error {
	return unmarshalWithCache(data, cid.unmarshalCached)
}

func (cid *CommandInteractionData) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return cid.unmarshalCached(dec, nil)
}

func (cid *CommandInteractionData) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*cid = CommandInteractionData{}
		}
		return err
	}

	*cid = CommandInteractionData{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "id":
			err = cid.ID.UnmarshalJSONFrom(dec)
		case "guild_id":
			err = cid.GuildID.UnmarshalJSONFrom(dec)
		case "target_id":
			err = cid.TargetID.UnmarshalJSONFrom(dec)
		case "name":
			cid.Name, err = readJSONStringCached(dec, cache)
		case "type":
			var v uint8
			v, err = readJSONUint8(dec)
			cid.Type = CommandType(v)
		case "options":
			err = readCommandOptionSlice(&cid.Options, dec, cache)
		case "resolved":
			err = decodeResolvedPtr(&cid.Resolved, dec, cache)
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

func readCommandOptionSlice(dst *[]CommandInteractionOption, dec *jsontext.Decoder, cache *stringInternCache) error {
	if dec.PeekKind() == 'n' {
		*dst = nil
		return dec.SkipValue()
	}

	tok, err := dec.ReadToken()
	if err != nil {
		return err
	}
	if tok.Kind() != '[' {
		return errInvalidJSONArray
	}

	out := (*dst)[:0]
	for dec.PeekKind() != ']' {
		if cap(out) == 0 {
			out = make([]CommandInteractionOption, 0, 5)
		}
		var opt CommandInteractionOption
		if err := opt.unmarshalCached(dec, cache); err != nil {
			return err
		}
		out = append(out, opt)
	}

	_, err = dec.ReadToken()
	*dst = out
	return err
}

func (o *CommandInteractionOption) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return o.unmarshalCached(dec, nil)
}

func (o *CommandInteractionOption) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*o = CommandInteractionOption{}
		}
		return err
	}

	*o = CommandInteractionOption{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "name":
			o.Name, err = readJSONStringCached(dec, cache)
		case "type":
			var v uint8
			v, err = readJSONUint8(dec)
			o.Type = OptionType(v)
		case "focused":
			o.Focused, err = readJSONBool(dec)
		case "options":
			err = readCommandOptionSlice(&o.Options, dec, cache)
		case "value":
			o.Value, err = readCommandOptionValue(dec, cache)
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

func readCommandOptionValue(dec *jsontext.Decoder, cache *stringInternCache) (any, error) {
	switch dec.PeekKind() {
	case 'n':
		return nil, dec.SkipValue()
	case '"':
		return readJSONStringCached(dec, cache)
	case 't', 'f':
		return readJSONBool(dec)
	case '0':
		tok, err := dec.ReadToken()
		if err != nil {
			return nil, err
		}
		f, err := tok.Float()
		if err != nil {
			return nil, err
		}
		return f, nil
	default:
		var val any
		err := json.UnmarshalDecode(dec, &val)
		return val, err
	}
}

func (cid *ComponentInteractionData) UnmarshalJSON(data []byte) error {
	return unmarshalWithCache(data, cid.unmarshalCached)
}

func (cid *ComponentInteractionData) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return cid.unmarshalCached(dec, nil)
}

func (cid *ComponentInteractionData) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*cid = ComponentInteractionData{}
		}
		return err
	}

	*cid = ComponentInteractionData{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "custom_id":
			cid.CustomID, err = readJSONStringCached(dec, cache)
		case "component_type":
			cid.Type, err = readJSONComponentType(dec)
		case "values":
			err = readJSONStringSliceCached(&cid.Values, dec, cache)
		case "resolved":
			err = decodeResolvedPtr(&cid.Resolved, dec, cache)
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

func readJSONStringSliceCached(dst *[]string, dec *jsontext.Decoder, cache *stringInternCache) error {
	if dec.PeekKind() == 'n' {
		*dst = nil
		return dec.SkipValue()
	}

	tok, err := dec.ReadToken()
	if err != nil {
		return err
	}
	if tok.Kind() != '[' {
		return errInvalidJSONArray
	}

	out := (*dst)[:0]
	for dec.PeekKind() != ']' {
		if cap(out) == 0 {
			out = make([]string, 0, 4)
		}
		s, err := readJSONStringCached(dec, cache)
		if err != nil {
			return err
		}
		out = append(out, s)
	}

	_, err = dec.ReadToken()
	*dst = out
	return err
}

func (msd *ModalInteractionData) UnmarshalJSON(data []byte) error {
	return unmarshalWithCache(data, msd.unmarshalCached)
}

func (msd *ModalInteractionData) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return msd.unmarshalCached(dec, nil)
}

func (msd *ModalInteractionData) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*msd = ModalInteractionData{}
		}
		return err
	}

	*msd = ModalInteractionData{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "custom_id":
			msd.CustomID, err = readJSONStringCached(dec, cache)
		case "components":
			var list componentSlice[ModalComponent]
			if err := list.UnmarshalJSONFrom(dec); err != nil {
				return err
			}
			msd.Components = []ModalComponent(list)
		case "resolved":
			err = decodeResolvedPtr(&msd.Resolved, dec, cache)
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

func decodeResolvedPtr(dst **InteractionDataResolved, dec *jsontext.Decoder, cache *stringInternCache) error {
	if dec.PeekKind() == 'n' {
		*dst = nil
		return dec.SkipValue()
	}

	resolved := new(InteractionDataResolved)
	if err := resolved.unmarshalCached(dec, cache); err != nil {
		return err
	}
	*dst = resolved
	return nil
}

func (r *InteractionDataResolved) UnmarshalJSON(data []byte) error {
	return unmarshalWithCache(data, r.unmarshalCached)
}

func (r *InteractionDataResolved) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return r.unmarshalCached(dec, nil)
}

func (r *InteractionDataResolved) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*r = InteractionDataResolved{}
		}
		return err
	}

	*r = InteractionDataResolved{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "users":
			err = unmarshalSnowflakeMap(&r.Users, dec, cache, makeUserID, (*User).unmarshalCached)
		case "members":
			err = unmarshalSnowflakeMap(&r.Members, dec, cache, makeUserID, (*Member).unmarshalCached)
		case "roles":
			err = unmarshalSnowflakeMap(&r.Roles, dec, cache, makeRoleID, (*Role).unmarshalCached)
		case "channels":
			err = unmarshalSnowflakeMap(&r.Channels, dec, cache, makeChannelID, (*PartialChannel).unmarshalCached)
		case "messages":
			err = unmarshalSnowflakeMap(&r.Messages, dec, cache, makeMessageID, func(m *Message, d *jsontext.Decoder, _ *stringInternCache) error {
				return m.UnmarshalJSONFrom(d)
			})
		case "attachments":
			err = unmarshalSnowflakeMap(&r.Attachments, dec, cache, makeAttachmentID, func(a *Attachment, d *jsontext.Decoder, _ *stringInternCache) error {
				return json.UnmarshalDecode(d, a)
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

func unmarshalSnowflakeMap[K comparable, V any](dst *map[K]V, dec *jsontext.Decoder, cache *stringInternCache, keyFn func(Snowflake) K, decVal func(*V, *jsontext.Decoder, *stringInternCache) error) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*dst = nil
		}
		return err
	}

	if dec.PeekKind() == '}' {
		_, err := dec.ReadToken()
		return err
	}

	m := make(map[K]V, 4)
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		id, ok := parseUint64Bytes(key)
		if !ok {
			return ErrInvalidSnowflake
		}

		var val V
		if err := decVal(&val, dec, cache); err != nil {
			return err
		}
		m[keyFn(Snowflake(id))] = val
	}

	_, err = dec.ReadToken()
	*dst = m
	return err
}

func makeUserID(s Snowflake) UserID             { return UserID{Snowflake: s} }
func makeRoleID(s Snowflake) RoleID             { return RoleID{Snowflake: s} }
func makeChannelID(s Snowflake) ChannelID       { return ChannelID{Snowflake: s} }
func makeMessageID(s Snowflake) MessageID       { return MessageID{Snowflake: s} }
func makeAttachmentID(s Snowflake) AttachmentID { return AttachmentID{Snowflake: s} }

func (pc *PartialChannel) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return pc.unmarshalCached(dec, nil)
}

func (pc *PartialChannel) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*pc = PartialChannel{}
		}
		return err
	}

	*pc = PartialChannel{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "name":
			pc.Name, err = readJSONStringCached(dec, cache)
		case "member":
			err = json.UnmarshalDecode(dec, &pc.Member)
		case "applied_tags":
			err = json.UnmarshalDecode(dec, &pc.AppliedTags)
		case "id":
			err = pc.ID.UnmarshalJSONFrom(dec)
		case "guild_id":
			err = pc.GuildID.UnmarshalJSONFrom(dec)
		case "parent_id":
			err = pc.ParentID.UnmarshalJSONFrom(dec)
		case "owner_id":
			err = pc.OwnerID.UnmarshalJSONFrom(dec)
		case "last_message_id":
			err = pc.LastMessageID.UnmarshalJSONFrom(dec)
		case "last_pin_timestamp":
			err = json.UnmarshalDecode(dec, &pc.LastPinTimestamp)
		case "topic":
			pc.Topic, err = readJSONStringCached(dec, cache)
		case "permissions":
			pc.PermissionFlags, err = readStringBitSet(dec)
		case "app_permissions":
			pc.AppPermissionFlags, err = readStringBitSet(dec)
		case "flags":
			pc.Flags, err = readJSONBitSet(dec)
		case "position":
			pc.Position, err = readJSONUint32(dec)
		case "rate_limit_per_user":
			pc.RateLimitPerUser, err = readJSONUint32(dec)
		case "bitrate":
			pc.Bitrate, err = readJSONUint32(dec)
		case "user_limit":
			pc.UserLimit, err = readJSONUint32(dec)
		case "message_count":
			pc.MessageCount, err = readJSONUint32(dec)
		case "member_count":
			pc.MemberCount, err = readJSONUint32(dec)
		case "total_message_sent":
			pc.TotalMessageSent, err = readJSONUint32(dec)
		case "default_auto_archive_duration":
			var v uint16
			v, err = readJSONUint16(dec)
			pc.DefaultAutoArchiveDuration = v
		case "video_quality_mode":
			var v uint8
			v, err = readJSONUint8(dec)
			pc.VideoQualityMode = ChannelVideoQualityMode(v)
		case "rtc_region":
			pc.RTCRegion, err = readJSONStringCached(dec, cache)
		case "nsfw":
			pc.NSFW, err = readJSONBool(dec)
		case "thread_metadata":
			err = json.UnmarshalDecode(dec, &pc.ThreadMetadata)
		case "type":
			var v uint8
			v, err = readJSONUint8(dec)
			pc.Type = ChannelType(v)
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
