package discord

import (
	json "encoding/json/v2"
	"strings"
	"testing"
)

func TestColorPickerComponent(t *testing.T) {
	raw := []byte(`{"type":28,"id":2,"custom_id":"accent_color","required":true,"default":5793266}`)

	component, err := UnmarshalComponent(raw)
	if err != nil {
		t.Fatalf("UnmarshalComponent: %v", err)
	}
	picker, ok := component.(ColorPickerComponent)
	if !ok {
		t.Fatalf("component type = %T, want ColorPickerComponent", component)
	}
	if picker.ID != 2 || picker.CustomID != "accent_color" || picker.Default == nil ||
		*picker.Default != 5793266 || picker.Required == nil || !*picker.Required {
		t.Fatalf("unexpected picker: %+v", picker)
	}

	var label LabelComponent
	if err := json.Unmarshal([]byte(`{"type":18,"label":"Accent color","component":`+string(raw)+`}`), &label); err != nil {
		t.Fatalf("unmarshal Label: %v", err)
	}
	if _, ok := label.Component.(ColorPickerComponent); !ok {
		t.Fatalf("label child type = %T, want ColorPickerComponent", label.Component)
	}

	var optional ColorPickerComponent
	if err := json.Unmarshal([]byte(`{"type":28,"custom_id":"banner_color","required":false}`), &optional); err != nil {
		t.Fatalf("unmarshal optional picker: %v", err)
	}
	if optional.Required == nil || *optional.Required {
		t.Fatalf("expected explicit required:false, got %#v", optional.Required)
	}
	if encoded := string(mustMarshalJSON(t, optional)); !strings.Contains(encoded, `"required":false`) {
		t.Fatalf("expected required:false to be serialized, got %s", encoded)
	}

	var submitted ColorPickerComponent
	if err := json.Unmarshal([]byte(`{"type":28,"custom_id":"accent_color","value":null}`), &submitted); err != nil {
		t.Fatalf("unmarshal submitted picker: %v", err)
	}
	if submitted.Value != nil {
		t.Fatalf("expected nil value for null, got %v", *submitted.Value)
	}

	itx := ModalInteraction{Data: ModalInteractionData{
		Components: []ModalComponent{
			LabelComponent{
				Type:  LabelComponentType,
				Label: "Accent color",
				Component: ColorPickerComponent{
					Type:     ColorPickerComponentType,
					CustomID: "accent_color",
					Value:    new(uint32(0x57F287)),
				},
			},
		},
	}}
	color, ok := itx.GetColorPickerValue("accent_color")
	if !ok || color != 0x57F287 {
		t.Fatalf("GetColorPickerValue = %#x, %v; want %#x, true", color, ok, uint32(0x57F287))
	}
	if _, ok := itx.GetColorPickerValue("missing"); ok {
		t.Fatal("expected missing picker to return false")
	}

	noValue := ModalInteraction{Data: ModalInteractionData{
		Components: []ModalComponent{
			LabelComponent{
				Type:      LabelComponentType,
				Label:     "Banner color",
				Component: ColorPickerComponent{Type: ColorPickerComponentType, CustomID: "banner_color"},
			},
		},
	}}
	if _, ok := noValue.GetColorPickerValue("banner_color"); ok {
		t.Fatal("expected picker without value to return false")
	}
}

func TestColorPickerMarshalSemantics(t *testing.T) {
	zero := uint32(0)
	picker := ColorPickerComponent{
		Type:     ColorPickerComponentType,
		CustomID: "color",
		Default:  &zero,
	}
	encoded := string(mustMarshalJSON(t, picker))
	if !strings.Contains(encoded, `"default":0`) {
		t.Fatalf("expected explicit default:0, got %s", encoded)
	}
	if strings.Contains(encoded, `"required"`) || strings.Contains(encoded, `"value"`) {
		t.Fatalf("expected nil optional fields to be omitted, got %s", encoded)
	}
}

var (
	_ InteractiveComponent = ColorPickerComponent{}
	_ LabelChildComponent  = ColorPickerComponent{}
)
