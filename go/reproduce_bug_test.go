package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleProfileCrash(t *testing.T) {
	req, err := http.NewRequest("GET", "/api/profile?id=missing", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleProfile)

	// We expect this to panic, so we should recover
	defer func() {
		if r := recover(); r != nil {
			t.Logf("Recovered from panic: %v", r)
		} else {
			t.Error("Expected code to panic, but it didn't")
		}
	}()

	handler.ServeHTTP(rr, req)
}

func TestHandleProfileUserCrash(t *testing.T) {
	// ID "4" exists in cache logic (returns profile) but user not in map (returns nil user)
	req, err := http.NewRequest("GET", "/api/profile?id=4", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleProfile)

	// We expect this to panic as well if profile.User is accessed
	defer func() {
		if r := recover(); r != nil {
			t.Logf("Recovered from panic: %v", r)
		} else {
			t.Error("Expected code to panic, but it didn't")
		}
	}()

	handler.ServeHTTP(rr, req)
}
