package game

import (
	"context"
	"testing"
)

func TestSupportedChannel(t *testing.T) {
	if !SupportedChannel("ag") || !SupportedChannel("sa") || !SupportedChannel("og") || !SupportedChannel("pt") {
		t.Fatal("known channels should be supported")
	}
	if SupportedChannel("xxx") {
		t.Fatal("unknown channel should not be supported")
	}
}

func TestMockLoginToken(t *testing.T) {
	p := &MockProvider{}
	token, url, err := p.LoginToken(context.Background(), 123, "ag")
	if err != nil {
		t.Fatal(err)
	}
	if token == "" || url == "" {
		t.Fatal("token/url must not be empty")
	}
	if _, _, err := p.LoginToken(context.Background(), 123, "xxx"); err == nil {
		t.Fatal("unsupported channel should error")
	}
}

func TestMockTransfer(t *testing.T) {
	p := &MockProvider{}
	r, err := p.Transfer(context.Background(), 123, "ag", TransferIn, 100)
	if err != nil {
		t.Fatal(err)
	}
	if r.ThirdOrderNo == "" {
		t.Fatal("third order no must not be empty")
	}
	if _, err := p.Transfer(context.Background(), 123, "ag", 9, 100); err == nil {
		t.Fatal("invalid transfer type should error")
	}
	if _, err := p.Transfer(context.Background(), 123, "xxx", TransferIn, 100); err == nil {
		t.Fatal("unsupported channel should error")
	}
}

func TestDefaultProviderNotNil(t *testing.T) {
	if ProviderDefault() == nil {
		t.Fatal("default provider must not be nil")
	}
}
