package ecode

import "testing"

func TestClient_Default(t *testing.T) {
	if ClientDefault != 0 {
		t.Fatalf("expected ClientDefault=0, got %d", ClientDefault)
	}
}

func TestClient_String(t *testing.T) {
	tests := []struct {
		client Client
		want   string
	}{
		{ClientDefault, "Default"},
		{NewClient(1), "Client(1)"},
		{CustomClientStart, "Client(1000)"},
		{NewClient(2000), "Client(2000)"},
	}
	for _, tt := range tests {
		if got := tt.client.String(); got != tt.want {
			t.Errorf("Client.String() = %q, want %q", got, tt.want)
		}
	}
}

func TestConfig_Fields(t *testing.T) {
	c := Config{
		Client: NewClient(1),
	}
	if c.Client != NewClient(1) {
		t.Fatalf("expected Client(1), got %d", c.Client)
	}
}

func TestClient_CustomClient(t *testing.T) {
	tests := []struct {
		client   Client
		expected string
	}{
		{CustomClientStart, "Client(1000)"},
		{NewClient(2000), "Client(2000)"},
	}
	for _, tt := range tests {
		if tt.client.String() != tt.expected {
			t.Errorf("Client(%d).String() = %q, want %q", tt.client, tt.client.String(), tt.expected)
		}
	}
}
