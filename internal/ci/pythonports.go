package ci

import (
	"bufio"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// runCheckP5Ledger ports tests/scripts/check-p5-ledger.py.
func runCheckP5Ledger(c *Cmd, args []string) int {
	repo := c.Env("MAIN_REPO")
	if repo == "" {
		home, _ := os.UserHomeDir()
		repo = filepath.Join(home, "Workspace/ats-co-driver")
	}
	ledger := ""
	jsonOut := "tests/reports/p6-p5-ledger-check.json"
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--repo":
			if i+1 >= len(args) {
				c.PEL("--repo requires a value")
				return ExitUsage
			}
			i++
			repo = args[i]
		case "--ledger":
			if i+1 >= len(args) {
				c.PEL("--ledger requires a value")
				return ExitUsage
			}
			i++
			ledger = args[i]
		case "--json":
			if i+1 >= len(args) {
				c.PEL("--json requires a value")
				return ExitUsage
			}
			i++
			jsonOut = args[i]
		default:
			c.PE("unknown arg: %s\n", args[i])
			return ExitUsage
		}
	}
	path := ledger
	if path == "" {
		path = filepath.Join(repo, "docs/refactor/evidence/p5/diff-ledger-final.json")
	}
	out := Obj("schema", "p6/p5-ledger-check/v1", "ledger", path, "ok", false,
		"errors", []any{}, "warnings", []any{}, "stats", Obj())
	data, ok := c.TryReadFile(path)
	if !ok {
		msg := "ledger unreadable: [Errno 2] No such file or directory: '" + path + "'"
		out.Set("errors", []any{msg})
		if !filepath.IsAbs(jsonOut) {
			jsonOut = filepath.Join(c.Root, jsonOut)
		}
		c.MkdirAll(filepath.Dir(jsonOut))
		c.WriteJSON(jsonOut, out, 2)
		c.PL(string(MarshalPyJSON(out, -1)))
		return ExitFail
	}
	doc, err := PyLoad(data)
	if err != nil {
		out.Set("errors", []any{"ledger unreadable: " + err.Error()})
		if !filepath.IsAbs(jsonOut) {
			jsonOut = filepath.Join(c.Root, jsonOut)
		}
		c.MkdirAll(filepath.Dir(jsonOut))
		c.WriteJSON(jsonOut, out, 2)
		c.PL(string(MarshalPyJSON(out, -1)))
		return ExitFail
	}
	entries := getSlice(doc, "entries")
	var known, accepted, blocked, gaps, final []any
	for _, e := range entries {
		switch getStr(e, "category") {
		case "KNOWN-DIFF":
			known = append(known, e)
		case "ACCEPTED-DIFF":
			accepted = append(accepted, e)
		case "GAP-CLOSED":
			gaps = append(gaps, e)
		case "FINAL-VERIFY":
			final = append(final, e)
		}
		if st := getStr(e, "status"); st == "blocked" || st == "deferred" {
			blocked = append(blocked, e)
		}
	}
	finalStatuses := []any{}
	for _, e := range final {
		finalStatuses = append(finalStatuses, getStr(e, "status"))
	}
	var unregistered any
	if v, ok := getO(doc, "unregistered"); ok {
		unregistered = v
	}
	stats := Obj("entries", len(entries), "known", len(known), "accepted", len(accepted),
		"gapClosed", len(gaps), "blocked", len(blocked), "finalVerify", finalStatuses,
		"unregistered", unregistered)
	out.Set("stats", stats)
	errs := []any{}
	warns := []any{}
	if unregisteredIsNonZero(unregistered) {
		errs = append(errs, "unregistered != 0")
	}
	for _, e := range known {
		if getStr(e, "leadApproval") == "" {
			errs = append(errs, fmtSprintf("KNOWN-DIFF without leadApproval: %s", getStr(e, "id")))
		}
		st := getStr(e, "status")
		if st != "approved" {
			errs = append(errs, fmtSprintf("KNOWN-DIFF not approved: %s", getStr(e, "id")))
			if st != "pending-approval" {
				warns = append(warns, fmtSprintf("KNOWN-DIFF status %s: %s", st, getStr(e, "id")))
			}
		}
	}
	for _, e := range accepted {
		if getStr(e, "leadApproval") == "" || getStr(e, "status") != "approved" {
			errs = append(errs, fmtSprintf("ACCEPTED-DIFF not approved: %s", getStr(e, "id")))
		}
	}
	if len(gaps) < 7 {
		errs = append(errs, fmtSprintf("GAP-CLOSED < 7 (got %d)", len(gaps)))
	}
	if len(final) == 0 || getStr(final[0], "status") != "pass" {
		errs = append(errs, "FINAL-VERIFY is not PASS")
	}
	var unapprovedBlocked []any
	for _, e := range blocked {
		if getStr(e, "phase") != "P6" {
			unapprovedBlocked = append(unapprovedBlocked, getStr(e, "id"))
		}
	}
	if len(unapprovedBlocked) > 0 {
		head := unapprovedBlocked
		if len(head) > 5 {
			head = head[:5]
		}
		errs = append(errs, fmtSprintf("blocked entries outside P6: %s", MarshalPyJSON(head, -1)))
	}
	out.Set("errors", errs)
	out.Set("warnings", warns)
	out.Set("ok", len(errs) == 0)
	if !filepath.IsAbs(jsonOut) {
		jsonOut = filepath.Join(c.Root, jsonOut)
	}
	c.MkdirAll(filepath.Dir(jsonOut))
	c.WriteJSON(jsonOut, out, 2)
	printed := Obj("ok", len(errs) == 0, "stats", stats,
		"errors", headAny(errs, 5), "warnings", headAny(warns, 5))
	c.PL(string(MarshalPyJSON(printed, -1)))
	if len(errs) == 0 {
		return ExitOK
	}
	return ExitFail
}

func headAny(list []any, n int) []any {
	if len(list) > n {
		return list[:n]
	}
	return list
}

// unregisteredIsNonZero mirrors python's "unregistered != 0": numbers compare by
// value, any other non-nil value counts as non-zero, and nil is a failure too.
func unregisteredIsNonZero(v any) bool {
	switch n := v.(type) {
	case nil:
		return true
	case int64:
		return n != 0
	case float64:
		return n != 0
	case int:
		return n != 0
	}
	return true
}

// runGenManifest ports scripts/gen_manifest.py.
func runGenManifest(c *Cmd, args []string) int {
	out := ""
	version, commit, builtAt := "", "", ""
	targets := "host"
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--out", "--version", "--commit", "--built-at":
			flag := args[i]
			if i+1 >= len(args) {
				c.PEL(flag + " requires a value")
				return ExitUsage
			}
			i++
			switch flag {
			case "--out":
				out = args[i]
			case "--version":
				version = args[i]
			case "--commit":
				commit = args[i]
			case "--built-at":
				builtAt = args[i]
			}
		default:
			if !strings.HasPrefix(args[i], "--") {
				targets = args[i]
				continue
			}
			c.PE("unknown arg: %s\n", args[i])
			return ExitUsage
		}
	}
	if out == "" || version == "" || commit == "" || builtAt == "" {
		c.PEL("gen-manifest requires --out, --version, --commit, --built-at")
		return ExitUsage
	}
	if !filepath.IsAbs(out) {
		out = filepath.Join(c.Root, out)
	}
	names := c.ListDirNames(out)
	var artifacts []any
	for _, name := range names {
		p := filepath.Join(out, name)
		if !c.IsFile(p) || !strings.HasPrefix(name, "ats-co-driver") || strings.HasSuffix(name, ".json") {
			continue
		}
		info, _ := c.Stat(p)
		artifacts = append(artifacts, Obj("id", name, "path", name, "size", int(info.Size()), "sha256", c.Sha256File(p)))
	}
	inputs := Obj()
	if am := filepath.Join(c.Root, "assets/asset-manifest.json"); c.IsFile(am) {
		inputs.Set("assetsManifestSHA256", c.Sha256File(am))
	}
	if gs := filepath.Join(c.Root, "go.sum"); c.IsFile(gs) {
		inputs.Set("goSumSHA256", c.Sha256File(gs))
	}
	gover := ""
	if res := c.GoRes("version"); res.ExitCode == 0 {
		gover = strings.TrimSpace(res.Stdout)
	}
	unameOS, unameArch := c.GOOS, c.GOARCH
	doc := Obj("schemaVersion", 1, "version", version, "commit", commit, "builtAt", builtAt,
		"targets", targets, "artifacts", artifacts, "inputs", inputs,
		"toolchain", Obj("goVersion", gover, "os", unameOS, "arch", unameArch))
	manifestPath := filepath.Join(out, "build-manifest.json")
	c.WriteFile(manifestPath, append(MarshalPyJSON(doc, 2), 0x0a), 0o644)
	c.PL(string(MarshalPyJSON(Obj("artifacts", len(artifacts), "manifest", manifestPath, "version", version), -1)))
	return c.Done(ExitOK)
}

// wsDialer opens a WebSocket TCP connection (injectable for tests).
type wsDialer func(address string, timeout time.Duration) (net.Conn, error)

func realWSDial(address string, timeout time.Duration) (net.Conn, error) {
	return net.DialTimeout("tcp", address, timeout)
}

var wsDial wsDialer = realWSDial

// readMore appends the next WebSocket byte chunk to buf; eof reports a closed
// connection (a read of zero bytes with an error, or a clean EOF).
func readMore(r *bufio.Reader, buf *[]byte) (int, bool) {
	chunk := make([]byte, 4096)
	n, err := r.Read(chunk)
	if n > 0 {
		*buf = append(*buf, chunk[:n]...)
		return n, false
	}
	// A read with no bytes and no error would spin the caller forever; treat it
	// as a closed connection so the frame loop always terminates.
	if err == nil {
		return 0, true
	}
	return 0, true
}

// runWSHello ports tests/handoff/ws_hello.py: connect to /ws and verify hello.
func runWSHello(c *Cmd, args []string) int {
	if len(args) < 1 {
		c.PEL("usage: codriver-ci ws-hello <url>")
		return ExitUsage
	}
	url := args[0]
	rest := url
	if i := strings.Index(url, "://"); i >= 0 {
		rest = url[i+3:]
	}
	hostport := rest
	if i := strings.Index(hostport, "/"); i >= 0 {
		hostport = hostport[:i]
	}
	host := hostport
	port := ""
	if i := strings.LastIndex(hostport, ":"); i >= 0 {
		host = hostport[:i]
		port = hostport[i+1:]
	}
	if host == "" || port == "" {
		c.PEL("bad url: " + url)
		return ExitFail
	}
	keyBytes := make([]byte, 16)
	if err := c.Rand(keyBytes); err != nil {
		c.PEL("rand: " + err.Error())
		return ExitFail
	}
	key := base64.StdEncoding.EncodeToString(keyBytes)
	req := "GET /ws HTTP/1.1\r\nHost: " + hostport + "\r\n" +
		"Upgrade: websocket\r\nConnection: Upgrade\r\n" +
		"Sec-WebSocket-Key: " + key + "\r\nSec-WebSocket-Version: 13\r\n\r\n"
	portNum, err := strconv.Atoi(port)
	if err != nil {
		c.PEL("bad port: " + port)
		return ExitFail
	}
	conn, err := wsDial(net.JoinHostPort(host, strconv.Itoa(portNum)), 5*time.Second)
	if err != nil {
		c.PEL("connect: " + err.Error())
		return ExitFail
	}
	defer conn.Close()
	if _, err := conn.Write([]byte(req)); err != nil {
		c.PEL("write: " + err.Error())
		return ExitFail
	}
	buf := []byte{}
	reader := bufio.NewReader(conn)
	for !strings.Contains(string(buf), "\r\n\r\n") {
		chunk := make([]byte, 4096)
		n, err := reader.Read(chunk)
		if n == 0 && err != nil {
			c.PEL("no handshake response")
			return ExitFail
		}
		buf = append(buf, chunk[:n]...)
		if n == 0 && err == nil {
			c.PEL("no handshake response")
			return ExitFail
		}
	}
	idx := strings.Index(string(buf), "\r\n\r\n")
	head := string(buf[:idx])
	payload := buf[idx+4:]
	firstLine := head
	if i := strings.Index(head, "\r\n"); i >= 0 {
		firstLine = head[:i]
	}
	if !strings.Contains(firstLine, " 101 ") {
		c.PEL("handshake failed: " + head)
		return ExitFail
	}
	deadline := c.Now().Add(5 * time.Second)
	// Bound the loop by iterations as well as wall time: a peer that trickles
	// bytes forever (or a test reader that never returns EOF) must terminate.
	const maxFrameIterations = 100000
	for iterations := 0; iterations < maxFrameIterations && c.Now().Before(deadline); iterations++ {
		if len(payload) >= 2 {
			b1, b2 := payload[0], payload[1]
			opcode := b1 & 0x0F
			length := int(b2 & 0x7F)
			off := 2
			if length == 126 {
				if len(payload) < 4 {
					more, eof := readMore(reader, &payload)
					if eof {
						c.PEL("connection closed before hello")
						return ExitFail
					}
					_ = more
					continue
				}
				length = int(binary.BigEndian.Uint16(payload[2:4]))
				off = 4
			} else if length == 127 {
				if len(payload) < 10 {
					if _, eof := readMore(reader, &payload); eof {
						c.PEL("connection closed before hello")
						return ExitFail
					}
					continue
				}
				length = int(binary.BigEndian.Uint64(payload[2:10]))
				off = 10
			}
			if len(payload) < off+length {
				if _, eof := readMore(reader, &payload); eof {
					c.PEL("connection closed before hello")
					return ExitFail
				}
				continue
			}
			frame := payload[off : off+length]
			if opcode == 1 {
				msg, err := PyLoad(frame)
				if err != nil {
					c.PEL("bad hello json: " + err.Error())
					return ExitFail
				}
				typ := getStr(msg, "type")
				if typ == "hello" || typ == "state" || asObj(msg).Has("settings") {
					keys := []any{}
					for _, k := range asObj(msg).Keys() {
						keys = append(keys, k)
					}
					sortAnyStrings(keys)
					c.PL(string(MarshalPyJSON(Obj("type", typ, "keys", keys), -1)))
					return ExitOK
				}
				c.PEL("unexpected hello payload: " + truncateStr(string(frame), 200))
				return ExitFail
			}
			if opcode == 8 {
				c.PEL("server closed before hello")
				return ExitFail
			}
			payload = payload[off+length:]
		} else {
			if _, eof := readMore(reader, &payload); eof {
				c.PEL("connection closed before hello")
				return ExitFail
			}
		}
	}
	c.PEL("timeout waiting for hello")
	return ExitFail
}

func sortAnyStrings(list []any) {
	for i := 1; i < len(list); i++ {
		for j := i; j > 0 && asStr(list[j]) < asStr(list[j-1]); j-- {
			list[j], list[j-1] = list[j-1], list[j]
		}
	}
}

func truncateStr(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

var _ = fmt.Sprintf
