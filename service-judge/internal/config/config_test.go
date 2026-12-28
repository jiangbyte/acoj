package config

import (
	"testing"
	"time"

	"github.com/zeromicro/go-zero/core/conf"
)

func TestCompilerConfigEffectiveDefaults(t *testing.T) {
	var zero CompilerConfig
	if got, want := zero.EffectiveTimeout(), 20*time.Second; got != want {
		t.Fatalf("EffectiveTimeout() = %s, want %s", got, want)
	}
	if got, want := zero.EffectiveMaxConcurrency(), 2; got != want {
		t.Fatalf("EffectiveMaxConcurrency() = %d, want %d", got, want)
	}

	custom := CompilerConfig{TimeoutMs: 15000, MaxConcurrency: 3}
	if got, want := custom.EffectiveTimeout(), 15*time.Second; got != want {
		t.Fatalf("EffectiveTimeout() = %s, want %s", got, want)
	}
	if got, want := custom.EffectiveMaxConcurrency(), 3; got != want {
		t.Fatalf("EffectiveMaxConcurrency() = %d, want %d", got, want)
	}

	invalid := CompilerConfig{TimeoutMs: -1, MaxConcurrency: 0}
	if got, want := invalid.EffectiveTimeout(), 20*time.Second; got != want {
		t.Fatalf("invalid EffectiveTimeout() = %s, want %s", got, want)
	}
	if got, want := invalid.EffectiveMaxConcurrency(), 2; got != want {
		t.Fatalf("invalid EffectiveMaxConcurrency() = %d, want %d", got, want)
	}
}

func TestCompilerConfigLoadsFromYAML(t *testing.T) {
	var defaults CompilerConfig
	if err := conf.LoadFromYamlBytes([]byte("{}\n"), &defaults); err != nil {
		t.Fatalf("load default compiler config: %v", err)
	}
	if got, want := defaults.EffectiveTimeout(), 20*time.Second; got != want {
		t.Fatalf("default EffectiveTimeout() = %s, want %s", got, want)
	}
	if got, want := defaults.EffectiveMaxConcurrency(), 2; got != want {
		t.Fatalf("default EffectiveMaxConcurrency() = %d, want %d", got, want)
	}

	var custom CompilerConfig
	if err := conf.LoadFromYamlBytes([]byte("TimeoutMs: 15000\nMaxConcurrency: 3\n"), &custom); err != nil {
		t.Fatalf("load custom compiler config: %v", err)
	}
	if got, want := custom.EffectiveTimeout(), 15*time.Second; got != want {
		t.Fatalf("custom EffectiveTimeout() = %s, want %s", got, want)
	}
	if got, want := custom.EffectiveMaxConcurrency(), 3; got != want {
		t.Fatalf("custom EffectiveMaxConcurrency() = %d, want %d", got, want)
	}
}
