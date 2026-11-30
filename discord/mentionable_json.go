package discord

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"time"
)

func (adc *AvatarDecoration) UnmarshalJSON(data []byte) error {
	return unmarshalWithCache(data, adc.unmarshalCached)
}

func (adc *AvatarDecoration) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return adc.unmarshalCached(dec, nil)
}

func (adc *AvatarDecoration) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*adc = AvatarDecoration{}
		}
		return err
	}

	*adc = AvatarDecoration{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "asset":
			adc.AssetHash, err = readJSONStringCached(dec, cache)
		case "sku_id":
			err = adc.SkuID.UnmarshalJSONFrom(dec)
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

func (u *User) UnmarshalJSON(data []byte) error {
	return unmarshalWithCache(data, u.unmarshalCached)
}

func (u *User) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return u.unmarshalCached(dec, nil)
}

func (u *User) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*u = User{}
		}
		return err
	}

	*u = User{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "id":
			err = u.ID.UnmarshalJSONFrom(dec)
		case "username":
			u.Username, err = readJSONStringCached(dec, cache)
		case "discriminator":
			u.Discriminator, err = readJSONStringCached(dec, cache)
		case "global_name":
			u.GlobalName, err = readJSONStringCached(dec, cache)
		case "avatar":
			u.AvatarHash, err = readJSONStringCached(dec, cache)
		case "banner":
			u.BannerHash, err = readJSONStringCached(dec, cache)
		case "locale":
			u.Locale, err = readJSONStringCached(dec, cache)
		case "avatar_decoration_data":
			if dec.PeekKind() == 'n' {
				u.AvatarDecorationData = nil
				err = dec.SkipValue()
			} else {
				decData := new(AvatarDecoration)
				err = decData.unmarshalCached(dec, cache)
				if err == nil {
					u.AvatarDecorationData = decData
				}
			}
		case "public_flags":
			u.PublicFlags, err = readJSONBitSet(dec)
		case "flags":
			u.Flags, err = readJSONBitSet(dec)
		case "collectibles":
			err = json.UnmarshalDecode(dec, &u.Collectibles)
		case "primary_guild":
			err = json.UnmarshalDecode(dec, &u.PrimaryGuild)
		case "accent_color":
			u.AccentColor, err = readJSONUint32(dec)
		case "premium_type":
			var v uint8
			v, err = readJSONUint8(dec)
			u.PremiumType = NitroType(v)
		case "bot":
			u.Bot, err = readJSONBool(dec)
		case "system":
			u.System, err = readJSONBool(dec)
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

func (m *Member) UnmarshalJSON(data []byte) error {
	return unmarshalWithCache(data, m.unmarshalCached)
}

func (m *Member) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return m.unmarshalCached(dec, nil)
}

func (m *Member) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*m = Member{}
		}
		return err
	}

	*m = Member{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "joined_at":
			err = readJSONTime(dec, &m.JoinedAt)
		case "communication_disabled_until":
			if dec.PeekKind() == 'n' {
				m.CommunicationDisabledUntil = nil
				err = dec.SkipValue()
			} else {
				ts := new(time.Time)
				err = readJSONTime(dec, ts)
				if err == nil {
					m.CommunicationDisabledUntil = ts
				}
			}
		case "premium_since":
			if dec.PeekKind() == 'n' {
				m.PremiumSince = nil
				err = dec.SkipValue()
			} else {
				ts := new(time.Time)
				err = readJSONTime(dec, ts)
				if err == nil {
					m.PremiumSince = ts
				}
			}
		case "avatar_decoration_data":
			if dec.PeekKind() == 'n' {
				m.AvatarDecorationData = nil
				err = dec.SkipValue()
			} else {
				decData := new(AvatarDecoration)
				err = decData.unmarshalCached(dec, cache)
				if err == nil {
					m.AvatarDecorationData = decData
				}
			}
		case "collectibles":
			err = json.UnmarshalDecode(dec, &m.Collectibles)
		case "user":
			if dec.PeekKind() == 'n' {
				m.User = nil
				err = dec.SkipValue()
			} else {
				u := new(User)
				err = u.unmarshalCached(dec, cache)
				if err == nil {
					m.User = u
				}
			}
		case "banner":
			m.GuildBannerHash, err = readJSONStringCached(dec, cache)
		case "avatar":
			m.GuildAvatarHash, err = readJSONStringCached(dec, cache)
		case "nick":
			m.Nickname, err = readJSONStringCached(dec, cache)
		case "roles":
			err = readRoleIDSlice(&m.RoleIDs, dec)
		case "flags":
			m.Flags, err = readJSONBitSet(dec)
		case "permissions":
			m.PermissionFlags, err = readStringBitSet(dec)
		case "deaf":
			m.Deaf, err = readJSONBool(dec)
		case "mute":
			m.Mute, err = readJSONBool(dec)
		case "pending":
			m.Pending, err = readJSONBool(dec)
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

func readRoleIDSlice(dst *[]RoleID, dec *jsontext.Decoder) error {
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
			out = make([]RoleID, 0, 4)
		}
		var id RoleID
		if err := id.UnmarshalJSONFrom(dec); err != nil {
			return err
		}
		out = append(out, id)
	}

	_, err = dec.ReadToken()
	*dst = out
	return err
}

func (r *Role) UnmarshalJSON(data []byte) error {
	return unmarshalWithCache(data, r.unmarshalCached)
}

func (r *Role) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	return r.unmarshalCached(dec, nil)
}

func (r *Role) unmarshalCached(dec *jsontext.Decoder, cache *stringInternCache) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*r = Role{}
		}
		return err
	}

	*r = Role{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "id":
			err = r.ID.UnmarshalJSONFrom(dec)
		case "name":
			r.Name, err = readJSONStringCached(dec, cache)
		case "icon":
			r.IconHash, err = readJSONStringCached(dec, cache)
		case "unicode_emoji":
			r.UnicodeEmoji, err = readJSONStringCached(dec, cache)
		case "color":
			r.Color, err = readJSONUint32(dec)
		case "permissions":
			r.PermissionFlags, err = readStringBitSet(dec)
		case "flags":
			r.Flags, err = readJSONBitSet(dec)
		case "hoist":
			r.Hoist, err = readJSONBool(dec)
		case "position":
			r.Position, err = readJSONUint8(dec)
		case "managed":
			r.Managed, err = readJSONBool(dec)
		case "mentionable":
			r.Mentionable, err = readJSONBool(dec)
		case "colors":
			err = r.Colors.UnmarshalJSONFrom(dec)
		case "tags":
			if dec.PeekKind() == 'n' {
				r.Tags = nil
				err = dec.SkipValue()
			} else {
				tag := new(RoleTag)
				err = tag.UnmarshalJSONFrom(dec)
				if err == nil {
					r.Tags = tag
				}
			}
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

func (rc *RoleColors) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*rc = RoleColors{}
		}
		return err
	}

	*rc = RoleColors{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "primary_color":
			rc.PrimaryColor, err = readJSONUint32(dec)
		case "secondary_color":
			if dec.PeekKind() == 'n' {
				rc.SecondaryColor = nil
				err = dec.SkipValue()
			} else {
				var v uint32
				v, err = readJSONUint32(dec)
				if err == nil {
					rc.SecondaryColor = &v
				}
			}
		case "tertiary_color":
			if dec.PeekKind() == 'n' {
				rc.TertiaryColor = nil
				err = dec.SkipValue()
			} else {
				var v uint32
				v, err = readJSONUint32(dec)
				if err == nil {
					rc.TertiaryColor = &v
				}
			}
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

func (rt *RoleTag) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*rt = RoleTag{}
		}
		return err
	}

	*rt = RoleTag{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "bot_id":
			err = rt.BotID.UnmarshalJSONFrom(dec)
		case "integration_id":
			err = rt.IntegrationID.UnmarshalJSONFrom(dec)
		case "subscription_listing_id":
			err = rt.SubscriptionListingID.UnmarshalJSONFrom(dec)
		case "premium_subscriber":
			rt.PremiumSubscriber, err = readJSONNullTrue(dec)
		case "available_for_purchase":
			rt.AvailableForPurchase, err = readJSONNullTrue(dec)
		case "guild_connections":
			rt.GuildConnections, err = readJSONNullTrue(dec)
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

func readJSONNullTrue(dec *jsontext.Decoder) (bool, error) {
	if dec.PeekKind() == 'n' {
		return true, dec.SkipValue()
	}
	return readJSONBool(dec)
}
