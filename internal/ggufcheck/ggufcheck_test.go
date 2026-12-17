package ggufcheck

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func wstr(b *bytes.Buffer, s string) {
	binary.Write(b, binary.LittleEndian, uint64(len(s)))
	b.WriteString(s)
}

func build(arch string, experts, used uint32, tensors map[string][]uint64, order []string) []byte {
	var b bytes.Buffer
	b.WriteString("GGUF")
	binary.Write(&b, binary.LittleEndian, uint32(3))
	binary.Write(&b, binary.LittleEndian, uint64(len(tensors)))
	kv := 2
	if experts > 0 {
		kv += 3 // two counts and one string array
	}
	binary.Write(&b, binary.LittleEndian, uint64(kv))
	wstr(&b, "general.architecture")
	binary.Write(&b, binary.LittleEndian, uint32(8))
	wstr(&b, arch)
	wstr(&b, "general.name")
	binary.Write(&b, binary.LittleEndian, uint32(8))
	wstr(&b, "tiny")
	if experts > 0 {
		wstr(&b, arch+".expert_count")
		binary.Write(&b, binary.LittleEndian, uint32(4))
		binary.Write(&b, binary.LittleEndian, experts)
		wstr(&b, arch+".expert_used_count")
		binary.Write(&b, binary.LittleEndian, uint32(4))
		binary.Write(&b, binary.LittleEndian, used)
		wstr(&b, "tokenizer.ggml.tokens")
		binary.Write(&b, binary.LittleEndian, uint32(9))
		binary.Write(&b, binary.LittleEndian, uint32(8))
		binary.Write(&b, binary.LittleEndian, uint64(2))
		wstr(&b, "a")
		wstr(&b, "bb")
	}
	for _, n := range order {
		wstr(&b, n)
		binary.Write(&b, binary.LittleEndian, uint32(len(tensors[n])))
		for _, d := range tensors[n] {
			binary.Write(&b, binary.LittleEndian, d)
		}
		binary.Write(&b, binary.LittleEndian, uint32(0))
		binary.Write(&b, binary.LittleEndian, uint64(0))
	}
	b.Write(make([]byte, 1000))
	return b.Bytes()
}

func write(t *testing.T, data []byte) string {
	p := filepath.Join(t.TempDir(), "m.gguf")
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestDense(t *testing.T) {
	p := write(t, build("llama", 0, 0, map[string][]uint64{"blk.0.ffn_up.weight": {10, 10}}, []string{"blk.0.ffn_up.weight"}))
	i, err := Read(p)
	if err != nil {
		t.Fatal(err)
	}
	if i.MoE() || i.TotalParams != 100 || i.ActiveParams != 100 || i.Arch != "llama" {
		t.Fatalf("%+v", i)
	}
	if !strings.Contains(i.Report(0), "DENSE") {
		t.Fatal(i.Report(0))
	}
}

func TestMoEReadsLess(t *testing.T) {
	ts := map[string][]uint64{"blk.0.attn.weight": {10, 10}, "blk.0.ffn_up_exps.weight": {10, 10, 8}}
	p := write(t, build("qwen3moe", 8, 2, ts, []string{"blk.0.attn.weight", "blk.0.ffn_up_exps.weight"}))
	i, err := Read(p)
	if err != nil {
		t.Fatal(err)
	}
	if !i.MoE() || i.TotalParams != 900 || i.ActiveParams != 100+200 {
		t.Fatalf("%+v", i)
	}
	if i.ActiveBytes() >= float64(i.FileBytes)/2 {
		t.Fatal("a MoE model must read less than the whole file")
	}
	if !strings.Contains(i.Report(50), "MoE") {
		t.Fatal(i.Report(50))
	}
}

func TestNotGGUFAndCut(t *testing.T) {
	if _, err := Read(write(t, []byte("hello world, not a model"))); err == nil {
		t.Fatal("want an error")
	}
	d := build("llama", 0, 0, map[string][]uint64{"x": {2}}, []string{"x"})
	if _, err := Read(write(t, d[:30])); err == nil {
		t.Fatal("want an error for a cut file")
	}
}
