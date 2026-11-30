package discord

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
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
			err = json.UnmarshalDecode(dec, &e.Author)
		case "thumbnail":
			err = json.UnmarshalDecode(dec, &e.Thumbnail)
		case "footer":
			err = json.UnmarshalDecode(dec, &e.Footer)
		case "image":
			err = json.UnmarshalDecode(dec, &e.Image)
		case "video":
			err = json.UnmarshalDecode(dec, &e.Video)
		case "audio":
			err = json.UnmarshalDecode(dec, &e.Audio)
		case "provider":
			err = json.UnmarshalDecode(dec, &e.Provider)
		case "timestamp":
			err = json.UnmarshalDecode(dec, &e.Timestamp)
		case "title":
			e.Title, err = readJSONString(dec)
		case "type":
			e.Type, err = readJSONString(dec)
		case "url":
			e.URL, err = readJSONString(dec)
		case "description":
			e.Description, err = readJSONString(dec)
		case "fields":
			err = json.UnmarshalDecode(dec, &e.Fields)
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
