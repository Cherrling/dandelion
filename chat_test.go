package main

import (
	"testing"
	"time"
)

func TestChatPropagation(t *testing.T) {
	// Start node 1
	n1, err := NewNode(9000, nil)
	if err != nil {
		t.Fatalf("n1: %v", err)
	}
	defer n1.Stop()
	n1.Start("")

	// Start node 2, bootstrap to node 1
	n2, err := NewNode(9001, nil)
	if err != nil {
		t.Fatalf("n2: %v", err)
	}
	defer n2.Stop()
	n2.Start("127.0.0.1:9000")

	// Wait for discovery
	time.Sleep(2 * time.Second)

	// Verify discovery
	if len(n1.Peers()) == 0 {
		t.Fatal("n1 has no peers after bootstrap")
	}
	if len(n2.Peers()) == 0 {
		t.Fatal("n2 has no peers after bootstrap")
	}
	t.Logf("discovery OK: n1=%d n2=%d", len(n1.Peers()), len(n2.Peers()))

	// Send chat from n2
	n2.BroadcastChat("hello from n2")
	time.Sleep(500 * time.Millisecond)

	// Check n1 received it
	msgs := n1.ChatMessages()
	found := false
	for _, m := range msgs {
		if m.Content == "hello from n2" && m.From == n2.ID() {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("n1 did not receive chat from n2. n1 messages: %+v", msgs)
	}
	t.Logf("chat propagation OK")

	// Check n2's own chat history
	msgs2 := n2.ChatMessages()
	found2 := false
	for _, m := range msgs2 {
		if m.Content == "hello from n2" && m.From == n2.ID() {
			found2 = true
			break
		}
	}
	if !found2 {
		t.Fatal("n2 should have its own chat in history")
	}
	t.Logf("self chat OK")
}
