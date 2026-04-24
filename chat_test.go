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

	// Send same content twice — should not be deduped
	n2.BroadcastChat("hello from n2")
	time.Sleep(500 * time.Millisecond)

	count := 0
	for _, m := range n1.ChatMessages() {
		if m.Content == "hello from n2" && m.From == n2.ID() {
			count++
		}
	}
	if count != 2 {
		t.Fatalf("n1 should have received 'hello from n2' twice, got %d", count)
	}
	t.Logf("duplicate content OK (count=%d)", count)
}

func TestBootstrapRetry(t *testing.T) {
	// Start node 2 first, bootstrapping to node 1 which isn't up yet
	n2, err := NewNode(9010, nil)
	if err != nil {
		t.Fatalf("n2: %v", err)
	}
	defer n2.Stop()
	n2.Start("127.0.0.1:9011")

	// Verify n2 has no peers yet
	time.Sleep(500 * time.Millisecond)
	if len(n2.Peers()) != 0 {
		t.Fatal("n2 should have no peers before n1 starts")
	}
	t.Logf("n2 alone OK")

	// Now start node 1
	n1, err := NewNode(9011, nil)
	if err != nil {
		t.Fatalf("n1: %v", err)
	}
	defer n1.Stop()
	n1.Start("")

	// n2 should discover n1 via bootstrap retry (every 10s, wait up to 15s)
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if len(n2.Peers()) > 0 && len(n1.Peers()) > 0 {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}

	if len(n2.Peers()) == 0 {
		t.Fatal("n2 never discovered n1 via bootstrap retry")
	}
	if len(n1.Peers()) == 0 {
		t.Fatal("n1 never discovered n2")
	}
	t.Logf("bootstrap retry OK: n1=%d n2=%d", len(n1.Peers()), len(n2.Peers()))
}
