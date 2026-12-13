package metrics

import "testing"

func TestCollectorPrunesGoneContainers(t *testing.T) {
	c := &collector{
		samples: []Sample{{Containers: map[string]Container{"a": {}}}, {Containers: map[string]Container{"b": {}}}},
		names:   map[string]string{"a": "web", "b": "db", "gone": "old"},
		images:  map[string]string{"a": "nginx", "gone": "busybox"},
	}
	c.pruneLocked()
	if _, ok := c.names["gone"]; ok || len(c.names) != 2 {
		t.Fatalf("names = %v", c.names)
	}
	if _, ok := c.images["gone"]; ok || len(c.images) != 1 {
		t.Fatalf("images = %v", c.images)
	}
}
