// Package ggufcheck reads the header of a GGUF model file (G14.23) and says,
// before the model is loaded, whether it is dense or mixture-of-experts and
// how much memory one generated word must read. Speed on a CPU or a small GPU
// is limited by that read, so the number is the plain predictor of speed.
// Nothing about any model is typed in here: everything comes from the file.
package ggufcheck

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// Info is what the header says.
type Info struct {
	Name         string
	Arch         string
	FileBytes    int64
	TotalParams  uint64 // all tensors
	ActiveParams uint64 // read per generated word (dense: = total)
	Experts      uint64 // 0 for a dense model
	ExpertsUsed  uint64
}

// MoE reports a mixture-of-experts model.
func (i Info) MoE() bool { return i.Experts > 1 }

// ActiveBytes is the memory one generated word reads.
func (i Info) ActiveBytes() float64 {
	if i.TotalParams == 0 {
		return 0
	}
	return float64(i.FileBytes) * float64(i.ActiveParams) / float64(i.TotalParams)
}

// TokensPerSecond is the upper bound given a memory bandwidth in GB/s.
func (i Info) TokensPerSecond(gbps float64) float64 {
	b := i.ActiveBytes()
	if b <= 0 {
		return 0
	}
	return gbps * 1e9 / b
}

// Read parses the GGUF file at path.
func Read(path string) (Info, error) {
	f, err := os.Open(path)
	if err != nil {
		return Info{}, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return Info{}, err
	}
	info, err := parse(bufio.NewReaderSize(f, 1<<20))
	info.FileBytes = st.Size()
	return info, err
}

type reader struct {
	r   *bufio.Reader
	err error
}

func (r *reader) u32() uint32 {
	var b [4]byte
	r.full(b[:])
	return binary.LittleEndian.Uint32(b[:])
}

func (r *reader) u64() uint64 {
	var b [8]byte
	r.full(b[:])
	return binary.LittleEndian.Uint64(b[:])
}

func (r *reader) full(b []byte) {
	if r.err == nil {
		_, r.err = io.ReadFull(r.r, b)
	}
}

func (r *reader) skip(n uint64) {
	for n > 0 && r.err == nil {
		step := n
		if step > 1<<30 {
			step = 1 << 30
		}
		var d int
		d, r.err = r.r.Discard(int(step))
		n -= uint64(d)
	}
}

func (r *reader) str(keep bool) string {
	n := r.u64()
	if r.err != nil {
		return ""
	}
	if !keep || n > 1<<20 {
		r.skip(n)
		return ""
	}
	b := make([]byte, n)
	r.full(b)
	return string(b)
}

var fixed = map[uint32]uint64{0: 1, 1: 1, 2: 2, 3: 2, 4: 4, 5: 4, 6: 4, 7: 1, 10: 8, 11: 8, 12: 8}

// value reads one value of type t; ints come back as numbers, strings as text.
func (r *reader) value(t uint32) (uint64, string) {
	switch t {
	case 8:
		return 0, r.str(true)
	case 9:
		et := r.u32()
		n := r.u64()
		if et == 8 {
			for i := uint64(0); i < n && r.err == nil; i++ {
				r.str(false)
			}
		} else if w, ok := fixed[et]; ok {
			r.skip(w * n)
		} else {
			r.err = fmt.Errorf("unknown array type %d", et)
		}
		return 0, ""
	}
	w, ok := fixed[t]
	if !ok {
		r.err = fmt.Errorf("unknown value type %d", t)
		return 0, ""
	}
	var b [8]byte
	r.full(b[:w])
	return binary.LittleEndian.Uint64(b[:]), ""
}

func parse(br *bufio.Reader) (Info, error) {
	r := &reader{r: br}
	var magic [4]byte
	r.full(magic[:])
	if r.err != nil || string(magic[:]) != "GGUF" {
		return Info{}, errors.New("not a GGUF file (no GGUF header)")
	}
	if v := r.u32(); v < 2 || v > 3 {
		return Info{}, fmt.Errorf("GGUF version %d is not supported", v)
	}
	nTensors, nKV := r.u64(), r.u64()
	if r.err != nil || nKV > 1<<20 || nTensors > 1<<24 {
		return Info{}, errors.New("GGUF header is damaged")
	}
	var info Info
	nums := map[string]uint64{}
	for i := uint64(0); i < nKV && r.err == nil; i++ {
		key := r.str(true)
		n, s := r.value(r.u32())
		switch {
		case key == "general.architecture":
			info.Arch = s
		case key == "general.name":
			info.Name = s
		case strings.HasSuffix(key, ".expert_count"), strings.HasSuffix(key, ".expert_used_count"):
			nums[key] = n
		}
	}
	var experts uint64 // parameters in the per-expert tensors
	for i := uint64(0); i < nTensors && r.err == nil; i++ {
		name := r.str(true)
		dims := r.u32()
		if dims > 8 {
			return info, errors.New("GGUF tensor table is damaged")
		}
		n := uint64(1)
		for d := uint32(0); d < dims; d++ {
			n *= r.u64()
		}
		r.u32() // type
		r.u64() // offset
		info.TotalParams += n
		if strings.Contains(name, "_exps") {
			experts += n
		}
	}
	if r.err != nil {
		return info, fmt.Errorf("GGUF header is cut short: %w", r.err)
	}
	info.Experts = nums[info.Arch+".expert_count"]
	info.ExpertsUsed = nums[info.Arch+".expert_used_count"]
	info.ActiveParams = info.TotalParams
	if info.MoE() && info.ExpertsUsed > 0 && info.ExpertsUsed <= info.Experts {
		info.ActiveParams = info.TotalParams - experts + experts*info.ExpertsUsed/info.Experts
	}
	return info, nil
}

// Report is the plain-language answer. gbps > 0 adds the speed bound.
func (i Info) Report(gbps float64) string {
	var b strings.Builder
	kind := "DENSE: every word reads the whole model"
	if i.MoE() {
		kind = fmt.Sprintf("MoE (mixture of experts): %d experts, %d used per word, so far less is read", i.Experts, i.ExpertsUsed)
	}
	fmt.Fprintf(&b, "%s (%s)\n", orDash(i.Name), orDash(i.Arch))
	fmt.Fprintf(&b, "Kind:    %s\n", kind)
	fmt.Fprintf(&b, "Size:    %.1f GB on disk, %.1f billion parameters", float64(i.FileBytes)/1e9, float64(i.TotalParams)/1e9)
	if i.MoE() {
		fmt.Fprintf(&b, " (%.1f billion used per word)", float64(i.ActiveParams)/1e9)
	}
	fmt.Fprintf(&b, "\nReads:   %.1f GB of memory for each word\n", i.ActiveBytes()/1e9)
	if gbps > 0 {
		fmt.Fprintf(&b, "Speed:   at most %.1f words/s at %.0f GB/s memory speed (real speed is lower)\n", i.TokensPerSecond(gbps), gbps)
	} else {
		fmt.Fprintf(&b, "Speed:   at most %.1f words/s for every 10 GB/s of memory speed (give yours with --bandwidth)\n", i.TokensPerSecond(10))
	}
	if !i.MoE() && i.ActiveBytes() > 12e9 {
		b.WriteString("Warning: a big dense model is slow on a CPU or a small GPU. A MoE model of the same size is much faster.\n")
	}
	return b.String()
}

func orDash(s string) string {
	if s == "" {
		return "unnamed"
	}
	return s
}
