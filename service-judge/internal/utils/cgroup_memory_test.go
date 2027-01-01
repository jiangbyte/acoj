package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMemoryLimitHitV2ReadsMax(t *testing.T) {
	dir := t.TempDir()
	events := "low 0\nhigh 0\nmax 4\noom 0\noom_kill 0\noom_group_kill 0\n"
	if err := os.WriteFile(filepath.Join(dir, "memory.events"), []byte(events), 0644); err != nil {
		t.Fatal(err)
	}
	group := &Group{Version: CgroupV2, Dir: dir}
	if !group.MemoryLimitHit() {
		t.Fatal("memory.events max>0 应判定为触顶")
	}
	if group.OOMKilled() {
		t.Fatal("只有 max 计数时不应报 OOM")
	}
}

func TestMemoryLimitHitV2ZeroMax(t *testing.T) {
	dir := t.TempDir()
	events := "low 0\nhigh 0\nmax 0\noom 0\noom_kill 0\n"
	if err := os.WriteFile(filepath.Join(dir, "memory.events"), []byte(events), 0644); err != nil {
		t.Fatal(err)
	}
	group := &Group{Version: CgroupV2, Dir: dir}
	if group.MemoryLimitHit() {
		t.Fatal("max=0 不应判定为触顶")
	}
}

func TestMemoryLimitHitV1ReadsFailcnt(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "memory.failcnt"), []byte("7\n"), 0644); err != nil {
		t.Fatal(err)
	}
	group := &Group{Version: CgroupV1, Dir: dir}
	if !group.MemoryLimitHit() {
		t.Fatal("failcnt>0 应判定为触顶")
	}
}

func TestMemoryLimitHitMissingFiles(t *testing.T) {
	group := &Group{Version: CgroupV2, Dir: t.TempDir()}
	if group.MemoryLimitHit() {
		t.Fatal("缺少 memory.events 时不应判定为触顶")
	}
	if (*Group)(nil).MemoryLimitHit() {
		t.Fatal("空 cgroup 不应判定为触顶")
	}
}
