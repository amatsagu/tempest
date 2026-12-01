package discord

import (
	json "encoding/json/v2"
	"testing"
)

func TestUnmarshalOverflowMenuComponents(t *testing.T) {
	raw := []byte(`{
		"type":25,
		"id":1,
		"groups":[
			{
				"label":"Manage",
				"components":[
					{"type":26,"id":2,"custom_id":"edit","label":"Edit","style":1},
					{"type":26,"id":3,"custom_id":"delete","label":"Delete","style":2,"description":"Cannot be undone"}
				]
			},
			{
				"components":[
					{"type":26,"id":4,"label":"Docs","style":3,"url":"https://discord.com/developers/docs"}
				]
			}
		]
	}`)

	component, err := UnmarshalComponent(raw)
	if err != nil {
		t.Fatalf("UnmarshalComponent: %v", err)
	}
	menu, ok := component.(OverflowMenuComponent)
	if !ok {
		t.Fatalf("component type = %T, want OverflowMenuComponent", component)
	}
	if menu.ID != 1 || len(menu.Groups) != 2 || menu.Groups[0].Label != "Manage" ||
		len(menu.Groups[0].Components) != 2 {
		t.Fatalf("unexpected menu: %+v", menu)
	}
	if item := menu.Groups[0].Components[0]; item.Type != MenuActionItemComponentType ||
		item.CustomID != "edit" || item.Style != DefaultMenuActionItemStyle {
		t.Fatalf("unexpected default item: %+v", item)
	}
	if item := menu.Groups[0].Components[1]; item.Style != DangerMenuActionItemStyle ||
		item.Description != "Cannot be undone" {
		t.Fatalf("unexpected danger item: %+v", item)
	}
	if item := menu.Groups[1].Components[0]; item.Style != LinkMenuActionItemStyle ||
		item.URL != "https://discord.com/developers/docs" || item.CustomID != "" {
		t.Fatalf("unexpected link item: %+v", item)
	}

	var row ActionRowComponent
	if err := json.Unmarshal([]byte(`{"type":1,"components":[`+string(raw)+`]}`), &row); err != nil {
		t.Fatalf("unmarshal ActionRow: %v", err)
	}
	if len(row.Components) != 1 {
		t.Fatalf("ActionRow has %d components, want 1", len(row.Components))
	}
	if _, ok := row.Components[0].(OverflowMenuComponent); !ok {
		t.Fatalf("ActionRow child type = %T, want OverflowMenuComponent", row.Components[0])
	}

	var section SectionComponent
	sectionRaw := []byte(`{"type":9,"components":[{"type":10,"content":"Text"}],"accessory":` + string(raw) + `}`)
	if err := json.Unmarshal(sectionRaw, &section); err != nil {
		t.Fatalf("unmarshal Section: %v", err)
	}
	if _, ok := section.Accessory.(OverflowMenuComponent); !ok {
		t.Fatalf("Section accessory type = %T, want OverflowMenuComponent", section.Accessory)
	}

	item, err := UnmarshalComponent([]byte(`{"type":26,"custom_id":"action","label":"Action","style":1}`))
	if err != nil {
		t.Fatalf("UnmarshalComponent(MenuActionItem): %v", err)
	}
	if _, ok := item.(MenuActionItemComponent); !ok {
		t.Fatalf("component type = %T, want MenuActionItemComponent", item)
	}
}

var (
	_ ActionRowChildComponent = OverflowMenuComponent{}
	_ AccessoryComponent      = OverflowMenuComponent{}
	_ InteractiveComponent    = OverflowMenuComponent{}
	_ AnyComponent            = MenuActionItemComponent{}
	_ InteractiveComponent    = MenuActionItemComponent{}
)
