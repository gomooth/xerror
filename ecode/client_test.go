package ecode

import "testing"

func TestClient_Values(t *testing.T) {
	clients := []struct {
		client Client
		name   string
	}{
		{ClientDefault, "ClientDefault"},
		{ClientWeb, "ClientWeb"},
		{ClientH5, "ClientH5"},
		{ClientApp, "ClientApp"},
		{ClientIOS, "ClientIOS"},
		{ClientAndroid, "ClientAndroid"},
		{ClientWechatPublicAccount, "ClientWechatPublicAccount"},
		{ClientWechatMiniProgram, "ClientWechatMiniProgram"},
	}

	for i, c := range clients {
		if int(c.client) != i {
			t.Fatalf("%s: expected %d, got %d", c.name, i, c.client)
		}
	}
}

func TestConfig_Fields(t *testing.T) {
	c := Config{
		Client: ClientWeb,
	}
	if c.Client != ClientWeb {
		t.Fatalf("expected ClientWeb, got %d", c.Client)
	}
}
