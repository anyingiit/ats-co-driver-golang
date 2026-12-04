package ci

import (
	"errors"
	"math"
	"os"
	"strings"
	"testing"
)

func TestPyJSONEncodeDecode(t *testing.T) {
	cases := []struct {
		in   any
		ind  int
		want string
	}{
		{Obj("a", 1), 2, "{\n  \"a\": 1\n}"},
		{Obj("a", 1), -1, "{\"a\": 1}"},
		{Obj(), 2, "{}"},
		{[]any{}, 2, "[]"},
		{[]any{1, "x"}, -1, "[1, \"x\"]"},
		{[]any{1, "x"}, 2, "[\n  1,\n  \"x\"\n]"},
		{nil, 2, "null"},
		{true, 2, "true"},
		{false, 2, "false"},
		{int64(7), 2, "7"},
		{1.5, 2, "1.5"},
		{1.0, 2, "1.0"},
		{0.0, 2, "0.0"},
		{math.Copysign(0, -1), 2, "-0.0"},
		{1e100, 2, "1e+100"},
		{1e-7, 2, "1e-07"},
		{123456789012345.0, 2, "123456789012345.0"},
		{0.0001, 2, "0.0001"},
		{math.NaN(), 2, "NaN"},
		{math.Inf(1), 2, "Infinity"},
		{math.Inf(-1), 2, "-Infinity"},
		{[]string{"a"}, -1, "[\"a\"]"},
		{Obj("k", []string{"a"}), -1, "{\"k\": [\"a\"]}"},
		{"q\"\\\n\r\t\b\f", 2, "\"q\\\"\\\\\\n\\r\\t\\b\\f\""},
		{"cafe\u0301", 2, "\"cafe\\u0301\""},
		{"\U0001F600", 2, "\"\\ud83d\\ude00\""},
	}
	for _, c := range cases {
		got := string(MarshalPyJSON(c.in, c.ind))
		if got != c.want {
			t.Fatalf("MarshalPyJSON(%#v, %d) = %q, want %q", c.in, c.ind, got, c.want)
		}
	}
}

func TestPyLoad(t *testing.T) {
	good := []string{
		"{\"a\":1,\"b\":[true,false,null],\"c\":{\"d\":\"x\"}}",
		" [1,2] ",
		"\"s\"",
	}
	for _, src := range good {
		v, err := PyLoad([]byte(src))
		if err != nil || v == nil {
			t.Fatalf("PyLoad(%q): %v %v", src, v, err)
		}
	}
	if v, err := PyLoad([]byte("3")); err != nil || asInt(v) != 3 {
		t.Fatalf("int: %v %v", v, err)
	}
	if v, err := PyLoad([]byte("3.5")); err != nil || asFloat(v) != 3.5 {
		t.Fatalf("float: %v %v", v, err)
	}
	if v, err := PyLoad([]byte("1e3")); err != nil || asFloat(v) != 1000 {
		t.Fatalf("exp: %v %v", v, err)
	}
	if v, err := PyLoad([]byte("-12")); err != nil || asInt(v) != -12 {
		t.Fatalf("neg: %v %v", v, err)
	}
	if v, err := PyLoad([]byte("\"a\\u0041b\"")); err != nil || asStr(v) != "aAb" {
		t.Fatalf("unicode esc: %v %v", v, err)
	}
	if v, err := PyLoad([]byte("\"\\ud83d\\ude00\"")); err != nil || asStr(v) != "\U0001F600" {
		t.Fatalf("surrogate: %v %v", v, err)
	}
	if v, err := PyLoad([]byte("\"a\\/b\"")); err != nil || asStr(v) != "a/b" {
		t.Fatalf("slash: %v %v", v, err)
	}
	bad := []string{"", "{", "{\"a\"", "{\"a\":}", "[1", "[1,", "\"abc", "\"\\q\"", "tru", "x", "1 2", "{\"a\":1,}", "{\"a\":1 }x", "\"\\u12"}
	for _, src := range bad {
		if _, err := PyLoad([]byte(src)); err == nil {
			t.Fatalf("PyLoad(%q) expected error", src)
		}
	}
	if v, err := PyLoad([]byte("{\"a\":1,\"a\":2}")); err != nil || asObj(v).Len() != 2 {
		t.Fatalf("duplicate keys: %v %v", v, err)
	}
}

func TestPyObjAccessors(t *testing.T) {
	o := Obj("a", 1, "b", "s", "c", []any{1}, "d", true, "e", Obj("f", 2), "g", 2.5, "h", int64(3))
	if o.Len() != 7 {
		t.Fatalf("Len = %d", o.Len())
	}
	if !o.Has("a") || o.Has("zz") {
		t.Fatal("Has")
	}
	if got := getInt(o, "a"); got != 1 {
		t.Fatalf("getInt = %d", got)
	}
	if got := getStr(o, "b"); got != "s" {
		t.Fatalf("getStr = %q", got)
	}
	if got := getSlice(o, "c"); len(got) != 1 {
		t.Fatalf("getSlice = %v", got)
	}
	if got := asFloat(mustGet(o, "g")); got != 2.5 {
		t.Fatalf("asFloat = %v", got)
	}
	if got := asInt(mustGet(o, "h")); got != 3 {
		t.Fatalf("asInt int64 = %d", got)
	}
	if got := asInt(nil); got != 0 {
		t.Fatalf("asInt nil = %d", got)
	}
	if got := asFloat("x"); got != 0 {
		t.Fatalf("asFloat string = %v", got)
	}
	if got := asStr(3); got != "" {
		t.Fatalf("asStr int = %q", got)
	}
	if asBool("no") {
		t.Fatal("asBool")
	}
	if asObj("x") != nil || asSlice("x") != nil {
		t.Fatal("nil conversions")
	}
	if _, ok := getO("x", "k"); ok {
		t.Fatal("getO on non-object")
	}
	if getInt("x", "k") != 0 || getStr("x", "k") != "" || getSlice("x", "k") != nil {
		t.Fatal("accessors on non-object")
	}
	if got := o.Keys(); len(got) != 7 || got[0] != "a" {
		t.Fatalf("Keys = %v", got)
	}
	if pyBool(true) != "True" || pyBool(false) != "False" {
		t.Fatal("pyBool")
	}
	if pyStr(1.0) != "1.0" {
		t.Fatalf("pyStr = %q", pyStr(1.0))
	}
	if pyRound(1.23456, 2) != 1.23 {
		t.Fatalf("pyRound = %v", pyRound(1.23456, 2))
	}
}

func TestFnmatch(t *testing.T) {
	cases := []struct {
		name, pat string
		want      bool
	}{
		{"a.go", "*.go", true},
		{"a.go", "*.py", false},
		{"abc", "a?c", true},
		{"abc", "a[bd]c", true},
		{"abc", "a[b]c", true},
		{"abc", "a[!b]c", false},
		{"abc", "a[b-d]c", true},
		{"abc", "a", false},
		{"abc", "*", true},
		{"a[b", "a[b", true},
		{"a[b", "a[*", true},
		{"abc", "a[", false},
		{"abc", "a[]x", false},
		{"xabc", "a[^b]c", false},
	}
	for _, c := range cases {
		if got := fnmatch(c.name, c.pat); got != c.want {
			t.Fatalf("fnmatch(%q, %q) = %v, want %v", c.name, c.pat, got, c.want)
		}
	}
}

func TestHelpers(t *testing.T) {
	if got := fmtSprintf("%d-%s", 1, "a"); got != "1-a" {
		t.Fatalf("fmtSprintf = %q", got)
	}
	if !containsStr([]string{"a"}, "a") || containsStr([]string{"a"}, "b") {
		t.Fatal("containsStr")
	}
	if !hasAnyPrefix("internal/x", []string{"internal/"}) || hasAnyPrefix("other", []string{"internal/"}) {
		t.Fatal("hasAnyPrefix")
	}
	if maxInt(3, 1) != 3 || minInt(3, 1) != 1 {
		t.Fatal("max/min")
	}
	if !isDigits("123") || isDigits("") || isDigits("1a") {
		t.Fatal("isDigits")
	}
	if got := toAnySlice([]string{"a"}); len(got) != 1 {
		t.Fatal("toAnySlice")
	}
	if headAny([]any{1, 2, 3}, 2) == nil || len(headAny([]any{1}, 2)) != 1 {
		t.Fatal("headAny")
	}
	if got := sortedUnique([]string{"b", "a", "b"}); len(got) != 2 || got[0] != "a" {
		t.Fatalf("sortedUnique = %v", got)
	}
	if got := splitNFromRight("a b c", " ", 2); len(got) != 3 || got[2] != "c" {
		t.Fatalf("splitNFromRight = %v", got)
	}
	if got := splitNFromRight("abc", " ", 2); len(got) != 1 {
		t.Fatalf("splitNFromRight no sep = %v", got)
	}
	if len(splitLines("a\nb\n")) != 2 || len(splitLines("")) != 0 {
		t.Fatal("splitLines")
	}
	if truncateStr("abcdef", 3) != "abc" || truncateStr("ab", 3) != "ab" {
		t.Fatal("truncateStr")
	}
	if valueOrQ("") != "?" || valueOrQ("x") != "x" {
		t.Fatal("valueOrQ")
	}
	if got := gateSummary([]string{"A"}, map[string]string{"A": "pass"}); got != "A=pass" {
		t.Fatalf("gateSummary = %q", got)
	}
	list := []any{"b", "a"}
	sortAnyStrings(list)
	if asStr(list[0]) != "a" {
		t.Fatalf("sortAnyStrings = %v", list)
	}
}

// ---- dep seams ----

func TestMemFSSeamBehaviours(t *testing.T) {
	fs := newMemFS()
	if _, err := fs.ReadFile("/missing"); err == nil {
		t.Fatal("missing read")
	}
	if _, err := fs.Stat("/x"); err == nil {
		t.Fatal("missing stat")
	}
	if err := fs.WriteFile("/d/f", []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	if info, err := fs.Stat("/d/f"); err != nil || info.Size() != 2 {
		t.Fatalf("stat file: %v %v", info, err)
	}
	if info, err := fs.Stat("/d"); err != nil || !info.IsDir() {
		t.Fatalf("stat dir: %v %v", info, err)
	}
	entries, err := fs.ReadDir("/d")
	if err != nil || len(entries) != 1 || entries[0].Name() != "f" {
		t.Fatalf("readdir: %v %v", entries, err)
	}
	if _, err := fs.ReadDir("/nope"); err == nil {
		t.Fatal("readdir missing")
	}
	if err := fs.Chmod("/d/f", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := fs.Rename("/d/f", "/d/g"); err != nil {
		t.Fatal(err)
	}
	if err := fs.Rename("/d/zz", "/d/y"); err == nil {
		t.Fatal("rename missing")
	}
	if err := fs.Remove("/d/zz"); err == nil {
		t.Fatal("remove missing")
	}
	if err := fs.Remove("/d/g"); err != nil {
		t.Fatal(err)
	}
	if err := fs.Symlink("/target", "/d/link"); err != nil {
		t.Fatal(err)
	}
	if err := fs.RemoveAll("/d"); err != nil {
		t.Fatal(err)
	}
	fs2 := newMemFS()
	_ = fs2.WriteFile("/a/b/c", []byte("x"), 0o644)
	_ = fs2.MkdirAll("/a/b2", 0o755)
	entries, err = fs2.ReadDir("/a")
	if err != nil || len(entries) != 2 {
		t.Fatalf("nested readdir: %v %v", entries, err)
	}
	if !entries[0].IsDir() && !entries[1].IsDir() {
		t.Fatal("expected a directory entry")
	}
	fs3 := newMemFS()
	fs3.failOp("read", "/r", errors.New("boom"))
	if _, err := fs3.ReadFile("/r"); err == nil {
		t.Fatal("injected read")
	}
	fs3.failOp("write", "/w", errors.New("boom"))
	if err := fs3.WriteFile("/w", nil, 0o644); err == nil {
		t.Fatal("injected write")
	}
	fs3.failOp("mkdir", "/m", errors.New("boom"))
	if err := fs3.MkdirAll("/m", 0o755); err == nil {
		t.Fatal("injected mkdir")
	}
	fs3.failOp("removeall", "/ra", errors.New("boom"))
	if err := fs3.RemoveAll("/ra"); err == nil {
		t.Fatal("injected removeall")
	}
	fs3.failOp("remove", "/rm", errors.New("boom"))
	if err := fs3.Remove("/rm"); err == nil {
		t.Fatal("injected remove")
	}
	fs3.failOp("rename", "/rn", errors.New("boom"))
	if err := fs3.Rename("/rn", "/x"); err == nil {
		t.Fatal("injected rename")
	}
	fs3.failOp("stat", "/st", errors.New("boom"))
	if _, err := fs3.Stat("/st"); err == nil {
		t.Fatal("injected stat")
	}
	fs3.failOp("readdir", "/rd", errors.New("boom"))
	if _, err := fs3.ReadDir("/rd"); err == nil {
		t.Fatal("injected readdir")
	}
	fs3.failOp("chmod", "/ch", errors.New("boom"))
	if err := fs3.Chmod("/ch", 0o755); err == nil {
		t.Fatal("injected chmod")
	}
	fs3.failOp("symlink", "/sl", errors.New("boom"))
	if err := fs3.Symlink("/t", "/sl"); err == nil {
		t.Fatal("injected symlink")
	}
}

func TestFakeProcessAndRunner(t *testing.T) {
	p := &fakeProcess{code: 3}
	if err := p.Signal(os.Interrupt); err != nil {
		t.Fatal(err)
	}
	if code, err := p.Wait(); code != 3 || err != nil {
		t.Fatalf("Wait = %d %v", code, err)
	}
	if !p.Exited() || len(p.sig) != 1 {
		t.Fatalf("signals = %v", p.sig)
	}
	r := newFakeRunner()
	r.respond = func(line string) Result { return Result{ExitCode: 0, Stdout: line} }
	_ = r.Run(nil, "x", []string{"y"}, "/", nil)
	_ = r.Run(nil, "x", nil, "/", nil)
	if !r.hasCall("x y") || !r.hasCall("x") {
		t.Fatalf("calls = %v", r.calls)
	}
	if _, err := r.Start(nil, "s", nil, "", nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := r.LookPath("nope"); err == nil {
		t.Fatal("lookpath miss")
	}
	r2 := newFakeRunner()
	r2.lookup["go"] = "/bin/go"
	if got, err := r2.LookPath("go"); err != nil || got != "/bin/go" {
		t.Fatal("lookpath hit")
	}
	r2.startErr = errors.New("start boom")
	if _, err := r2.Start(nil, "s", nil, "", nil, nil, nil); err == nil {
		t.Fatal("start error")
	}
	r3 := newFakeRunner()
	fp := &fakeProcess{}
	r3.proc = fp
	got, err := r3.Start(nil, "s", nil, "", nil, nil, nil)
	if err != nil || got != fp {
		t.Fatal("start proc passthrough")
	}
}

func TestInfoAndEntry(t *testing.T) {
	fi := fakeInfo{name: "n", size: 4}
	if fi.Name() != "n" || fi.Size() != 4 || fi.Mode() != 0o644 || fi.IsDir() || fi.Sys() != nil {
		t.Fatal("fakeInfo")
	}
	if fi.ModTime().Unix() != 0 {
		t.Fatal("modtime")
	}
	de := fakeDirEntry{name: "d"}
	if de.Name() != "d" || de.IsDir() || de.Type() != 0 {
		t.Fatal("fakeDirEntry")
	}
	if info, err := de.Info(); err != nil || info.Name() != "d" {
		t.Fatal("entry info")
	}
	di := fakeInfo{name: "d", dir: true, mode: os.ModeDir | 0o755}
	if !di.IsDir() {
		t.Fatal("dir info")
	}
}

func TestParseGoImports(t *testing.T) {
	src := "package x\n\nimport (\n\t\"fmt\"\n\talias \"os\"\n)\n\nimport \"strings\"\n"
	got := goFileImports(src)
	want := []string{"fmt", "os", "strings"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("goFileImports = %v", got)
	}
	if got := goFileImports("package x\n"); len(got) != 0 {
		t.Fatalf("no imports = %v", got)
	}
}
