package discord

import (
	json "encoding/json/v2"
	"strings"
	"testing"
)

func TestUnmarshalCollapsibleComponents(t *testing.T) {
	raw := []byte(`{
		"type":24,
		"id":1,
		"items":[
			{
				"label":"What's new",
				"description":"Highlights from this release",
				"expanded":true,
				"components":[
					{"type":10,"content":"- Search now includes archived threads."},
					{"type":1,"components":[{"type":2,"style":1,"label":"Open","custom_id":"open"}]},
					{"type":14,"divider":false}
				]
			},
			{
				"label":"Known issues",
				"components":[
					{"type":12,"items":[{"media":{"url":"https://example.com/preview.png"}}]}
				]
			}
		]
	}`)

	component, err := UnmarshalComponent(raw)
	if err != nil {
		t.Fatalf("UnmarshalComponent: %v", err)
	}
	collapsible, ok := component.(CollapsibleComponent)
	if !ok {
		t.Fatalf("component type = %T, want CollapsibleComponent", component)
	}
	if collapsible.ID != 1 || len(collapsible.Items) != 2 {
		t.Fatalf("unexpected collapsible: %+v", collapsible)
	}

	first := collapsible.Items[0]
	if first.Label != "What's new" || first.Description != "Highlights from this release" || !first.Expanded {
		t.Fatalf("unexpected first item: %+v", first)
	}
	if len(first.Components) != 3 {
		t.Fatalf("first item has %d components, want 3", len(first.Components))
	}
	if _, ok := first.Components[0].(TextDisplayComponent); !ok {
		t.Fatalf("child type = %T, want TextDisplayComponent", first.Components[0])
	}
	if _, ok := first.Components[1].(ActionRowComponent); !ok {
		t.Fatalf("child type = %T, want ActionRowComponent", first.Components[1])
	}
	if _, ok := first.Components[2].(SeparatorComponent); !ok {
		t.Fatalf("child type = %T, want SeparatorComponent", first.Components[2])
	}
	if collapsible.Items[1].Expanded {
		t.Fatal("second item should default to collapsed")
	}

	encoded := string(mustMarshalJSON(t, collapsible))
	if !strings.Contains(encoded, `"expanded":true`) {
		t.Fatalf("expected expanded:true in %s", encoded)
	}
	if strings.Count(encoded, `"expanded"`) != 1 {
		t.Fatalf("expected expanded to be omitted when false, got %s", encoded)
	}

	var container ContainerComponent
	if err := json.Unmarshal([]byte(`{"type":17,"components":[`+string(raw)+`]}`), &container); err != nil {
		t.Fatalf("unmarshal Container: %v", err)
	}
	if _, ok := container.Components[0].(CollapsibleComponent); !ok {
		t.Fatalf("container child type = %T, want CollapsibleComponent", container.Components[0])
	}
}

func TestCollapsibleSkipsInvalidChildrenAndErrors(t *testing.T) {
	var item CollapsibleItem
	if err := json.Unmarshal([]byte(`{"label":"x","components":[{"type":2,"style":1,"label":"nope"}]}`), &item); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(item.Components) != 0 {
		t.Fatalf("expected non-CollapsibleChildComponent to be skipped, got %#v", item.Components)
	}

	invalid := []string{
		`{"type":24,"items":"bad"}`,
		`{"type":24,"items":[{"label":123}]}`,
		`{"type":24,"items":[{"label":"x","components":[{"type":99}]}]}`,
		`{"type":24,"items":[{"label":"x","expanded":"bad"}]}`,
	}
	for _, raw := range invalid {
		if _, err := UnmarshalComponent([]byte(raw)); err == nil {
			t.Fatalf("expected error for %s", raw)
		}
	}
}

var (
	_ LayoutComponent           = CollapsibleComponent{}
	_ MessageComponent          = CollapsibleComponent{}
	_ ContainerChildComponent   = CollapsibleComponent{}
	_ CollapsibleChildComponent = ActionRowComponent{}
	_ CollapsibleChildComponent = SectionComponent{}
	_ CollapsibleChildComponent = TextDisplayComponent{}
	_ CollapsibleChildComponent = MediaGalleryComponent{}
	_ CollapsibleChildComponent = FileComponent{}
	_ CollapsibleChildComponent = SeparatorComponent{}
)
