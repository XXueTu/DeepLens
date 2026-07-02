package database

import (
	"testing"
)

func TestNewRedis(t *testing.T) {
	srv := NewRedis()
	if srv == nil {
		t.Fatal("NewRedis() returned nil")
	}
}

func TestRedisHealth(t *testing.T) {
	srv := NewRedis()

	stats := srv.Health()

	if stats["redis_status"] != "up" {
		t.Fatalf("expected redis_status to be up, got %s", stats["redis_status"])
	}

	if _, ok := stats["redis_version"]; !ok {
		t.Fatalf("expected redis_version to be present, got %v", stats["redis_version"])
	}
}
