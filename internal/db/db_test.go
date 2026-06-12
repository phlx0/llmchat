package db_test

import (
	"database/sql"
	"testing"

	"github.com/phlx0/llmchat/internal/db"
)

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	database, err := db.Init(":memory:")
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	return database
}

func TestCreateAndListConversations(t *testing.T) {
	database := newTestDB(t)

	id, err := db.CreateConversation(database, "first")
	if err != nil {
		t.Fatalf("CreateConversation: %v", err)
	}
	if id == 0 {
		t.Fatal("expected non-zero id")
	}

	_, err = db.CreateConversation(database, "second")
	if err != nil {
		t.Fatalf("CreateConversation: %v", err)
	}

	convs, err := db.ListConversations(database)
	if err != nil {
		t.Fatalf("ListConversations: %v", err)
	}
	if len(convs) != 2 {
		t.Fatalf("expected 2 conversations, got %d", len(convs))
	}
}

func TestSaveAndGetMessages(t *testing.T) {
	database := newTestDB(t)

	id, err := db.CreateConversation(database, "test")
	if err != nil {
		t.Fatalf("CreateConversation: %v", err)
	}

	if err := db.SaveMessage(database, id, "user", "hello", ""); err != nil {
		t.Fatalf("SaveMessage user: %v", err)
	}
	if err := db.SaveMessage(database, id, "assistant", "hi there", "some thinking"); err != nil {
		t.Fatalf("SaveMessage assistant: %v", err)
	}

	msgs, err := db.GetMessages(database, id)
	if err != nil {
		t.Fatalf("GetMessages: %v", err)
	}
	if len(msgs) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(msgs))
	}
	if msgs[0].Role != "user" || msgs[0].Content != "hello" || msgs[0].Thinking != "" {
		t.Errorf("unexpected user message: %+v", msgs[0])
	}
	if msgs[1].Role != "assistant" || msgs[1].Content != "hi there" || msgs[1].Thinking != "some thinking" {
		t.Errorf("unexpected assistant message: %+v", msgs[1])
	}
}

func TestUpdateTitle(t *testing.T) {
	database := newTestDB(t)

	id, err := db.CreateConversation(database, "original")
	if err != nil {
		t.Fatalf("CreateConversation: %v", err)
	}

	if err := db.UpdateTitle(database, id, "updated"); err != nil {
		t.Fatalf("UpdateTitle: %v", err)
	}

	convs, err := db.ListConversations(database)
	if err != nil {
		t.Fatalf("ListConversations: %v", err)
	}
	if convs[0].Title != "updated" {
		t.Errorf("expected title %q, got %q", "updated", convs[0].Title)
	}
}

func TestDeleteConversation(t *testing.T) {
	database := newTestDB(t)

	id, err := db.CreateConversation(database, "to delete")
	if err != nil {
		t.Fatalf("CreateConversation: %v", err)
	}
	if err := db.SaveMessage(database, id, "user", "msg", ""); err != nil {
		t.Fatalf("SaveMessage: %v", err)
	}

	if err := db.DeleteConversation(database, id); err != nil {
		t.Fatalf("DeleteConversation: %v", err)
	}

	convs, err := db.ListConversations(database)
	if err != nil {
		t.Fatalf("ListConversations: %v", err)
	}
	if len(convs) != 0 {
		t.Fatalf("expected 0 conversations after delete, got %d", len(convs))
	}

	msgs, err := db.GetMessages(database, id)
	if err != nil {
		t.Fatalf("GetMessages: %v", err)
	}
	if len(msgs) != 0 {
		t.Fatalf("expected 0 messages after delete, got %d", len(msgs))
	}
}
