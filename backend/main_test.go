package main

import (
	"net/http/httptest"
	"testing"
)

func TestIsValidTitle(t *testing.T) {
	if isValidTitle("") != false {
		t.Error("空のタイトルは false のはず")
	}
	if isValidTitle("牛乳を買う") != true {
		t.Error("中身があるタイトルは true のはず")
	}
}

func TestAddEmptyTitle(t *testing.T) {
	req := httptest.NewRequest("GET", "/add?title=", nil)
	w := httptest.NewRecorder()

	addHandler(w, req)

	if w.Body.String() != "タイトルが空です" {
		t.Error("空のタイトルは弾かれるはず")
	}
}