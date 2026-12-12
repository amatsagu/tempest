package discord

import (
	"encoding/json/jsontext"
)

func (e *Embed) UnmarshalJSON(data []byte) error {
	return unmarshalWithDecoder(data, e.UnmarshalJSONFrom)
}

func (e *Embed) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*e = Embed{}
		}
		return err
	}

	*e = Embed{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "author":
			err = readJSONPtr(&e.Author, dec, (*EmbedAuthor).UnmarshalJSONFrom)
		case "thumbnail":
			err = readJSONPtr(&e.Thumbnail, dec, (*EmbedThumbnail).UnmarshalJSONFrom)
		case "footer":
			err = readJSONPtr(&e.Footer, dec, (*EmbedFooter).UnmarshalJSONFrom)
		case "image":
			err = readJSONPtr(&e.Image, dec, (*EmbedImage).UnmarshalJSONFrom)
		case "video":
			err = readJSONPtr(&e.Video, dec, (*EmbedVideo).UnmarshalJSONFrom)
		case "audio":
			err = readJSONPtr(&e.Audio, dec, (*EmbedAudio).UnmarshalJSONFrom)
		case "provider":
			err = readJSONPtr(&e.Provider, dec, (*EmbedProvider).UnmarshalJSONFrom)
		case "timestamp":
			err = readJSONTimePtr(&e.Timestamp, dec)
		case "title":
			e.Title, err = readJSONString(dec)
		case "type":
			e.Type, err = readJSONString(dec)
		case "url":
			e.URL, err = readJSONString(dec)
		case "description":
			e.Description, err = readJSONString(dec)
		case "fields":
			err = readJSONSlice(&e.Fields, dec, (*EmbedField).UnmarshalJSONFrom)
		case "components":
			var list componentSlice[MessageComponent]
			if err = list.UnmarshalJSONFrom(dec); err == nil {
				e.Components = []MessageComponent(list)
			}
		case "color":
			e.Color, err = readJSONUint32(dec)
		case "flags":
			e.Flags, err = readJSONBitSet(dec)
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

func (e *EmbedAuthor) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*e = EmbedAuthor{}
		}
		return err
	}

	*e = EmbedAuthor{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "name":
			e.Name, err = readJSONString(dec)
		case "url":
			e.URL, err = readJSONString(dec)
		case "icon_url":
			e.IconURL, err = readJSONString(dec)
		case "proxy_icon_url":
			e.ProxyIconURL, err = readJSONString(dec)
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

func (e *EmbedFooter) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*e = EmbedFooter{}
		}
		return err
	}

	*e = EmbedFooter{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "text":
			e.Text, err = readJSONString(dec)
		case "icon_url":
			e.IconURL, err = readJSONString(dec)
		case "proxy_icon_url":
			e.ProxyIconURL, err = readJSONString(dec)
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

func (e *EmbedField) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*e = EmbedField{}
		}
		return err
	}

	*e = EmbedField{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "name":
			e.Name, err = readJSONString(dec)
		case "value":
			e.Value, err = readJSONString(dec)
		case "inline":
			e.Inline, err = readJSONBool(dec)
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

func (e *EmbedProvider) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*e = EmbedProvider{}
		}
		return err
	}

	*e = EmbedProvider{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "url":
			e.URL, err = readJSONString(dec)
		case "name":
			e.Name, err = readJSONString(dec)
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

func (e *EmbedAudio) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		if isNull {
			*e = EmbedAudio{}
		}
		return err
	}

	*e = EmbedAudio{}
	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return err
		}

		switch string(key) {
		case "url":
			e.URL, err = readJSONString(dec)
		case "proxy_url":
			e.ProxyURL, err = readJSONString(dec)
		case "content_type":
			e.ContentType, err = readJSONString(dec)
		case "description":
			e.Description, err = readJSONString(dec)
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

type embedMediaFields struct {
	URL                string
	ProxyURL           string
	ContentType        string
	Placeholder        string
	Description        string
	Flags              EmbedMediaFlags
	Width              uint32
	Height             uint32
	PlaceholderVersion uint32
}

func readEmbedMedia(dec *jsontext.Decoder) (embedMediaFields, bool, error) {
	var m embedMediaFields

	isNull, err := consumeJSONObjectStart(dec)
	if err != nil || isNull {
		return m, isNull, err
	}

	for dec.PeekKind() != '}' {
		key, err := readJSONKeyBytes(dec)
		if err != nil {
			return m, false, err
		}

		switch string(key) {
		case "url":
			m.URL, err = readJSONString(dec)
		case "proxy_url":
			m.ProxyURL, err = readJSONString(dec)
		case "content_type":
			m.ContentType, err = readJSONString(dec)
		case "placeholder":
			m.Placeholder, err = readJSONString(dec)
		case "description":
			m.Description, err = readJSONString(dec)
		case "flags":
			m.Flags, err = readJSONBitSet(dec)
		case "width":
			m.Width, err = readJSONUint32(dec)
		case "height":
			m.Height, err = readJSONUint32(dec)
		case "placeholder_version":
			m.PlaceholderVersion, err = readJSONUint32(dec)
		default:
			err = dec.SkipValue()
		}
		if err != nil {
			return m, false, err
		}
	}

	_, err = dec.ReadToken()
	return m, false, err
}

func (e *EmbedThumbnail) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	m, isNull, err := readEmbedMedia(dec)
	if err != nil || isNull {
		if isNull {
			*e = EmbedThumbnail{}
		}
		return err
	}

	*e = EmbedThumbnail(m)
	return nil
}

func (e *EmbedImage) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	m, isNull, err := readEmbedMedia(dec)
	if err != nil || isNull {
		if isNull {
			*e = EmbedImage{}
		}
		return err
	}

	*e = EmbedImage(m)
	return nil
}

func (e *EmbedVideo) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	m, isNull, err := readEmbedMedia(dec)
	if err != nil || isNull {
		if isNull {
			*e = EmbedVideo{}
		}
		return err
	}

	*e = EmbedVideo(m)
	return nil
}
