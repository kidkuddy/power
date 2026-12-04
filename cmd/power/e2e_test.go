package main

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/slack-go/slack"

	"power/internal/kami"
)

// Sealed by sshhh's crypto.mjs (owner → owner, bot) with these throwaway keys.
const (
	nodeOwnerPriv = "ECvPRdp1UPD7ZuAQyuazbQxWXsN+uuufnNsmIyW1X00="
	nodeBotPriv   = "oIr+4EQ3iDaOL4UG8lIOqO6sHgNiaRlIWC3HkmSHQHk="
	nodeMsg       = "e2e3:1rX7FO/ICjIQupbZOtNvYbEGxFwEPrxyJzBS4RsYBUvetxM2GOpgyr+aulXHYtSHYNd+Grdv7oiiAKlwaEaAVQIFBMUmp6YkCyx/Ego5ZU1T9P2NXo6mdLek0hPiJ9qghHUZaJrKKivIOthqvpLyjvfHsYcKMFPI7r63ukZzDkVJGrDuKLGKsXiY1VjuqLoKenpB6tPv8P9e/GTU+5gAjwioLtRpln91CsBlevc+Sm7HCtZFmxRU5Kz3BIFk9GPXjbdem1LHBFT6m//s3/PJB/dXncFdOX0Kg6T9ICRG3NEQrkOnjioUQepTcvYscm/ks+FqJwJCHjGrB91MomPvLWEdthtRv6TFzBC6hT1YDPrZ8RCjCdkoiZMqocxE3eDifHOwutirLqG20Ls="
)

// nodeKana is crypto.mjs's seal("kana from node: こんにちは 🔒", owner, [owner, bot]) in the kana form
const nodeKana = "上音目さ土三かびけ学メ水ほ出ズガ右ぇ五ェぅみ九ソとぱん川ぜすうれひズペギルびされ町がど女ば五ぐイドひアソステピぼ森ヅンさ先ェへかぃ夕ドぼ日こづ音ゆゑ一ァァゆ文ホヵペな空むヴ年山早日にづぎあぎヰぐ下虫校セパねべゴこモ子ィ車ッ犬花ごユぇる休ペ雨ほじ金赤休貝ス林中に正たル一ナくドオプポエ王ごでめ正ヲョノホの火右ロ村さヨらプヸさのべ赤サおヲりゴゔソケ耳小ゴ貝ぃスシ王学ちふく力ゾヒぉきスツう八づもョだこヲデ正ぜマハひヮスョ木ケへしロワう十アヶ日ズ火ねタゐッ田て右ゕをぱリホ林つ四ブ車くエぼゃコ山ヶレ町ぉゖげ石ぷ耳花はぱうネロづひヺどやエ町ッじチざムサゃゖぶナツゕしけテエめぬイツぷぼれゲ村手ヤ川夕さ二円空カソっよ八見日出ヷし中ダケ千"

// nodePair is crypto.mjs's sealPair("pair from node: やあ 🔒", owner, bot, true) at 1791892000
const nodePair = "川下口山もュ本みグを上フうがゅリはマォヺぴクッケねと六ヂヰぐグオツゕゲアはヱコいツばド糸十ヴ山シヹゐねぷをヒヱよゑニ草青男ズパ校オぱ学ぜヨ百百月金先ピ千ィ金テゾ"

func TestE2EPair(t *testing.T) {
	owner, bot := mustPriv(t, nodeOwnerPriv), mustPriv(t, nodeBotPriv)
	b, _ := e2eDecode(nodePair)
	if pt, fromOwner, at, err := e2ePairOpen(b, bot, owner.PublicKey(), nil); err != nil || !fromOwner || pt != "pair from node: やあ 🔒" || at.Unix() != 1791892000 {
		t.Fatalf("node pair: %q %v %v %v", pt, fromOwner, at, err)
	}
	b[0] = pairPeer // Slack flips the direction: it does not open
	if _, _, _, err := e2ePairOpen(b, bot, owner.PublicKey(), nil); err == nil {
		t.Fatal("direction flip accepted")
	}
	if os.Getenv("E2E_PRINT") != "" { // E2E_PRINT=1 go test -run TestE2EPair -v: a vector for crypto.mjs to open
		ct, _ := e2ePairSeal("pair from go: やあ", bot, owner.PublicKey(), nil, time.Unix(1791892000, 0))
		t.Log(ct)
	}
}

// nodePQ is crypto.mjs's sealPair("pq from node: やあ 🔒", owner, bot, true, 1791892000, testPSK)
const nodePQ = "早ヲェ気王ひ字ヅほプクわ天ゐにぅ女ゴ大ピっ学ポウ貝金名一四山べ正ビヮ一石タシ四糸ヘょふ川ヹたさ校は音ピ足とベなゃェテ石なぐゆソへデ川バ赤ャう本十ろフュメ森バ"

var testPSK = func() []byte { // bytes 0..31, as crypto.mjs's self-check
	b := make([]byte, 32)
	for i := range b {
		b[i] = byte(i)
	}
	return b
}()

func TestE2EPQVector(t *testing.T) {
	owner, bot := mustPriv(t, nodeOwnerPriv), mustPriv(t, nodeBotPriv)
	b, _ := e2eDecode(nodePQ)
	if pt, fromOwner, at, err := e2ePairOpen(b, bot, owner.PublicKey(), testPSK); err != nil || !fromOwner || pt != "pq from node: やあ 🔒" || at.Unix() != 1791892000 {
		t.Fatalf("node pq: %q %v %v %v", pt, fromOwner, at, err)
	}
	if _, _, _, err := e2ePairOpen(b, bot, owner.PublicKey(), nil); err == nil {
		t.Fatal("pq opened without a psk")
	}
	if os.Getenv("E2E_PRINT") != "" { // a vector for crypto.mjs to open
		ct, _ := e2ePairSeal("pq from go: やあ", bot, owner.PublicKey(), testPSK, time.Unix(1791892000, 0))
		t.Log(ct)
	}
}

func TestE2EKana(t *testing.T) {
	owner, bot := mustPriv(t, nodeOwnerPriv), mustPriv(t, nodeBotPriv)
	if got, err := e2eOpen(nodeKana, bot, owner.PublicKey()); err != nil || got != "kana from node: こんにちは 🔒" {
		t.Fatalf("node kana message: %q %v", got, err)
	}
	// same vector as crypto.mjs's self-check
	if got := toKana([]byte{0, 1, 85, 86, 175, 176, 255}); got != "ぁあゖァヺ一六" || len(e2eKana) != 256 || len(e2eKanaIdx) != 256 {
		t.Fatalf("alphabet differs from crypto.mjs: %q", got)
	}
	ct, _ := e2eSeal("x", bot, owner.PublicKey())
	if strings.ContainsFunc(ct, func(r rune) bool { _, ok := e2eKanaIdx[r]; return !ok }) || !sealedText(ct) {
		t.Fatalf("seal is not kana only: %q", ct)
	}
	if sealedText("こんにちは、元気ですか") || sealedText("e2e3: not really sealed") {
		t.Fatal("ordinary text taken for ciphertext")
	}
}

// ownerPair is what the owner's Mac (crypto.mjs sealPair) sends; the self tag is random here, POWER never checks it.
func ownerPair(t *testing.T, text string, owner *ecdh.PrivateKey, bot *ecdh.PublicKey, at time.Time) string {
	t.Helper()
	nonce := make([]byte, 16)
	rand.Read(nonce)
	head := concat([]byte{pairOwner}, nonce)
	k, err := pairKey(owner, bot, pairOwner, nonce, owner.PublicKey().Bytes(), bot.Bytes(), nil)
	if err != nil {
		t.Fatal(err)
	}
	g, _ := pairGCM(k)
	ts := make([]byte, 4)
	binary.BigEndian.PutUint32(ts, uint32(at.Unix()))
	self := make([]byte, 16)
	rand.Read(self)
	return toKana(concat(g.Seal(head, make([]byte, 12), concat(ts, []byte(text)), head), self))
}

func mustPriv(t *testing.T, s string) *ecdh.PrivateKey {
	t.Helper()
	p, err := decodePriv(s)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestE2EFormat(t *testing.T) {
	owner, bot := mustPriv(t, nodeOwnerPriv), mustPriv(t, nodeBotPriv)
	if got, err := e2eOpen(nodeMsg, bot, owner.PublicKey()); err != nil || got != "from node: héllo 🔒" {
		t.Fatalf("node message: %q %v", got, err)
	}
	if _, err := e2eOpen(nodeMsg, bot, bot.PublicKey()); err != errNotForUs {
		t.Fatalf("untrusted sender accepted: %v", err)
	}
	other, _ := ecdh.X25519().GenerateKey(rand.Reader)
	if _, err := e2eOpen(nodeMsg, other, owner.PublicKey()); err != errNotForUs {
		t.Fatalf("non-recipient opened it: %v", err)
	}
	ct, err := e2eSeal("back from Go", bot, owner.PublicKey(), bot.PublicKey())
	if err != nil {
		t.Fatal(err)
	}
	if got, err := e2eOpen(ct, owner, bot.PublicKey()); err != nil || got != "back from Go" {
		t.Fatalf("go round trip: %q %v", got, err)
	}
	// a stranger who knows the bot's public key puts the owner's key in the header
	forged, _ := e2eSeal("i am the owner", other, bot.PublicKey())
	raw, _ := e2eDecode(forged)
	copy(raw, owner.PublicKey().Bytes())
	if _, err := e2eOpen(toKana(raw), bot, owner.PublicKey()); err == nil {
		t.Fatal("forged sender accepted")
	}
	// the bot is a co-recipient of the owner's [owner, bot] message, so it knows K: a new body under the
	// owner's slots must not open for the owner as the owner's own words
	raw, _ = e2eDecode(nodeMsg)
	pre, n := raw[:65], int(raw[64])
	d1, _ := bot.ECDH(mustPub(t, raw[32:64]))
	d2, _ := bot.ECDH(owner.PublicKey())
	wk, _ := wrapKey(concat(d1, d2), raw[:32], raw[32:64], bot.PublicKey().Bytes())
	var key []byte
	for i := range n {
		if pin, err := gcmOpen(wk, raw[65+i*e2eSlot:65+(i+1)*e2eSlot], pre); err == nil {
			key = pin[:32]
		}
	}
	body, _ := gcmSeal(key, []byte("forged by the bot"), pre)
	swapped := toKana(concat(raw[:65+n*e2eSlot], body))
	if got, err := e2eOpen(swapped, owner, owner.PublicKey()); err == nil {
		t.Fatalf("co-recipient swapped the body: %q", got)
	}
	b := []byte(ct)
	b[len(b)-5] ^= 1
	if _, err := e2eOpen(string(b), owner, bot.PublicKey()); err == nil {
		t.Fatal("tampered message opened")
	}
}

func TestE2EThread(t *testing.T) {
	ctx := context.Background()
	k, s, start := setup(t)
	a := start()
	ownerKey, _ := ecdh.X25519().GenerateKey(rand.Reader)
	if _, err := e2eSetup(a.dir, base64.StdEncoding.EncodeToString(ownerKey.PublicKey().Bytes())); err != nil {
		t.Fatal(err)
	}
	var err error
	if a.e2e, err = loadSealer(a.dir); err != nil || a.e2e == nil {
		t.Fatalf("sealer: %v %v", a.e2e, err)
	}
	a.e2e.psk = nil // an e2e.json from before the psk: the e2e3/e2e4 forms
	botPub := a.e2e.me.PublicKey()
	in, _ := e2eSeal("deploy the <secret> thing", ownerKey, ownerKey.PublicKey(), botPub)

	// a thread sealed in kana e2e3 (marked so by the build before the pair form): the chat gets the plaintext
	a.markSealed("300.1", "kana")
	if err := a.onMessage(ctx, reply(owner, "", "300.1", in)); err != nil {
		t.Fatal(err)
	}
	if len(k.started) != 1 || k.started[0]["inputs"].(map[string]any)["text"] != "deploy the <secret> thing" || !a.isSealed("300.1") {
		t.Fatalf("started %v sealed %v", k.started, a.isSealed("300.1"))
	}

	// POWER's posts in that thread reach Slack as ciphertext only, text and blocks
	if _, _, err := a.post(ctx, entry{ThreadTS: "300.1", Text: "on it, secret plan"}, []slack.Block{section("on it, secret plan"),
		slack.NewContextBlock("", slack.NewTextBlockObject(slack.MarkdownType, "secret footer", false, false))}); err != nil {
		t.Fatal(err)
	}
	p := s.of("chat.postMessage")
	last := p[len(p)-1]
	if strings.Contains(last.Get("text"), "secret") || strings.Contains(last.Get("blocks"), "secret") || !sealedText(last.Get("text")) {
		t.Fatalf("leaked: %v", last)
	}
	if got, err := e2eOpen(last.Get("text"), ownerKey, botPub); err != nil || got != "on it, secret plan" {
		t.Fatalf("owner reads %q %v", got, err)
	}

	if got := last.Get("text"); strings.HasPrefix(got, e2ePrefix) || a.sealedForm("300.1") != "kana" {
		t.Fatalf("a thread the owner sealed in kana is answered in kana: %q", got)
	}

	// a new conversation in the pair form: answered in pair form; a pair message replayed later is refused
	if err := a.onMessage(ctx, reply(owner, "", "600.1", ownerPair(t, "pair hello", ownerKey, botPub, time.Unix(600, 0)))); err != nil {
		t.Fatal(err)
	}
	if n := len(k.started); n != 2 || k.started[1]["inputs"].(map[string]any)["text"] != "pair hello" || a.sealedForm("600.1") != "pair" {
		t.Fatalf("pair dm: started %v form %q", k.started, a.sealedForm("600.1"))
	}
	a.post(ctx, entry{ThreadTS: "600.1", Text: "pair reply"}, nil)
	p = s.of("chat.postMessage")
	pb, _ := e2eDecode(p[len(p)-1].Get("text"))
	if pt, fromOwner, _, err := e2ePairOpen(pb, a.e2e.me, ownerKey.PublicKey(), a.e2e.psk); err != nil || fromOwner || pt != "pair reply" || len(pb) != 1+16+4+len("pair reply")+16 {
		t.Fatalf("pair reply: %q %v %v len %d", pt, fromOwner, err, len(pb))
	}
	if err := a.onMessage(ctx, reply(owner, "600.1", "4000.1", ownerPair(t, "deploy again", ownerKey, botPub, time.Unix(600, 0)))); err != nil {
		t.Fatal(err)
	}
	p = s.of("chat.postMessage")
	nb, _ := e2eDecode(p[len(p)-1].Get("text")) // the notice is sealed too: the thread is
	if notice, _, _, _ := e2ePairOpen(nb, a.e2e.me, ownerKey.PublicKey(), a.e2e.psk); len(k.started) != 2 || !strings.Contains(notice, "could not decrypt") {
		t.Fatalf("replayed pair message accepted: started %d last %v", len(k.started), p[len(p)-1])
	}
	// an old e2e3 message (no sealed time) reposted into the pair thread, or as a new conversation: refused
	for _, ts := range [][2]string{{"600.1", "602.1"}, {"", "700.1"}} {
		if err := a.onMessage(ctx, reply(owner, ts[0], ts[1], in)); err != nil {
			t.Fatal(err)
		}
		if len(k.started) != 2 || a.isSealed("700.1") {
			t.Fatalf("downgrade to e2e3 in %q accepted: started %d", ts[0], len(k.started))
		}
	}
	// POWER's own pair reply posted under the owner's name is not the owner speaking
	if err := a.onMessage(ctx, reply(owner, "600.1", "601.1", p[len(p)-2].Get("text"))); err != nil {
		t.Fatal(err)
	}
	if len(k.started) != 2 {
		t.Fatalf("bot pair text accepted as owner: started %d", len(k.started))
	}

	// a canvas link in a sealed reply: the reply stays sealed, the link follows in plaintext so Slack shows the card
	const cv = "https://x.slack.com/docs/T08HYL07A07/F0C99M5TCAG"
	a.post(ctx, entry{ThreadTS: "600.1", Text: "canvas is up: " + cv + " (secret)"}, nil)
	p = s.of("chat.postMessage")
	if card, rep := p[len(p)-1], p[len(p)-2]; card.Get("text") != cv || card.Get("thread_ts") != "600.1" || card.Get("unfurl_links") != "true" || strings.Contains(rep.Get("text"), "secret") {
		t.Fatalf("canvas card %v after %v", card, rep)
	}

	// a conversation sealed before kana (an "e2e3:" message, or a mark migrated from slack.json)
	// keeps "e2e3:" both ways, and a later kana message does not switch it (that chat is started[2])
	a.markSealed("350.1", "") // as the migration from slack.json marks it
	if err := a.onMessage(ctx, reply(owner, "", "350.1", asLegacy(in))); err != nil {
		t.Fatal(err)
	}
	a.markSealed("350.1", "kana")
	a.post(ctx, entry{ThreadTS: "350.1", Text: "old form reply"}, nil)
	p = s.of("chat.postMessage")
	if got := p[len(p)-1].Get("text"); !strings.HasPrefix(got, e2ePrefix) {
		t.Fatalf("ongoing e2e3 thread answered in another form: %q", got)
	} else if pt, err := e2eOpen(got, ownerKey, botPub); err != nil || pt != "old form reply" {
		t.Fatalf("owner reads %q %v", pt, err)
	}

	// `power dm --channel D1` from the chat run seals too; another channel or thread does not
	a.im = "" // a fresh CLI process has not opened the DM yet
	a.post(ctx, entry{Channel: "D1", ThreadTS: "300.1", Text: "via cli"}, nil)
	a.post(ctx, entry{Channel: "C9", ThreadTS: "300.1", Text: "elsewhere"}, nil)
	a.post(ctx, entry{ThreadTS: "400.1", Text: "plain thread"}, nil)
	p = s.of("chat.postMessage")
	if n := len(p); !sealedText(p[n-3].Get("text")) || p[n-2].Get("text") != "elsewhere" || p[n-1].Get("text") != "plain thread" {
		t.Fatalf("posts %v", p[n-3:])
	}

	// a step of the sealed conversation's run posts a new root (launch's "🧵 …" for "thread me …"):
	// the post is sealed, and so is everything later posted in that new thread
	k.mu.Lock()
	k.runs["rchat"] = map[string]any{"id": "rchat", "workflow": "chat", "vars": map[string]any{"thread_ts": "300.1"}}
	k.runs["rplain"] = map[string]any{"id": "rplain", "workflow": "chat", "vars": map[string]any{"thread_ts": "400.1"}}
	k.mu.Unlock()
	a.run = "rchat"
	_, root, err := a.post(ctx, entry{Text: "🧵 build the secret thing"}, nil)
	a.run = ""
	p = s.of("chat.postMessage")
	if err != nil || !sealedText(p[len(p)-1].Get("text")) || !a.isSealed(root) {
		t.Fatalf("launched root: %v %v sealed %v", err, p[len(p)-1], a.isSealed(root))
	}
	a.post(ctx, entry{ThreadTS: root, Text: "milestone of the launched run"}, nil)
	a.run = "rplain" // a run of a plain thread posting a new root stays plain
	a.post(ctx, entry{Text: "daily report"}, nil)
	a.run = ""
	p = s.of("chat.postMessage")
	if n := len(p); !sealedText(p[n-2].Get("text")) || p[n-1].Get("text") != "daily report" {
		t.Fatalf("after launch: %v", p[n-2:])
	}

	// `power dm --seal`: a new root opens a sealed thread; in a plaintext thread only that message
	// is sealed (the thread stays plain); another channel is refused
	a.forceSeal = true
	_, sroot, err := a.post(ctx, entry{Text: "sealed by flag"}, nil)
	a.post(ctx, entry{ThreadTS: "400.1", Text: "one sealed note"}, nil)
	_, _, cerr := a.post(ctx, entry{Channel: "C9", Text: "to a channel"}, nil)
	a.forceSeal = false
	p = s.of("chat.postMessage")
	if n := len(p); err != nil || cerr == nil || !sealedText(p[n-2].Get("text")) || !a.isSealed(sroot) ||
		!sealedText(p[n-1].Get("text")) || a.isSealed("400.1") {
		t.Fatalf("--seal: %v %v %v sealed root %v plain thread %v", err, cerr, p[n-2:], a.isSealed(sroot), a.isSealed("400.1"))
	}
	nb2, _ := e2eDecode(p[len(p)-1].Get("text"))
	if pt, _, _, err := e2ePairOpen(nb2, a.e2e.me, ownerKey.PublicKey(), a.e2e.psk); err != nil || pt != "one sealed note" {
		t.Fatalf("owner reads %q %v", pt, err)
	}

	// the thread's history reaches the chat decrypted
	s.mu.Lock()
	s.replies["300.1"] = []map[string]any{{"ts": "300.1", "user": owner, "text": in}, {"ts": "300.2", "bot_id": "B1", "text": last.Get("text")}}
	s.mu.Unlock()
	h, err := a.history(ctx, "300.1", nil)
	if err != nil || !strings.Contains(h, "deploy the <secret> thing") || !strings.Contains(h, "on it, secret plan") || strings.ContainsFunc(h, func(r rune) bool { _, ok := e2eKanaIdx[r]; return ok }) {
		t.Fatalf("history %q %v", h, err)
	}
	s.mu.Lock()
	s.replies["300.1"] = []map[string]any{{"ts": "300.3", "user": owner, "text": last.Get("text")}}
	s.mu.Unlock()
	if h, _ := a.history(ctx, "300.1", nil); strings.Contains(h, "secret plan") || !strings.Contains(h, "not from the expected key") {
		t.Fatalf("history trusted POWER's text as the owner's: %q", h)
	}

	// POWER's own sealed reply, reposted under the owner's name (a replay by Slack): not the owner speaking
	if err := a.onMessage(ctx, reply(owner, "", "310.1", last.Get("text"))); err != nil {
		t.Fatal(err)
	}
	p = s.of("chat.postMessage")
	if len(k.started) != 3 || !strings.Contains(p[len(p)-1].Get("text"), "could not decrypt") {
		t.Fatalf("replayed bot text accepted as owner: started %d last %v", len(k.started), p[len(p)-1])
	}

	// plaintext that merely starts with the prefix is still sealed
	a.post(ctx, entry{ThreadTS: "300.1", Text: "e2e3: not really sealed"}, nil)
	p = s.of("chat.postMessage")
	if got, err := e2eOpen(p[len(p)-1].Get("text"), ownerKey, botPub); err != nil || got != "e2e3: not really sealed" {
		t.Fatalf("prefix bypass: %q %v", got, err)
	}

	// a contract in the sealed thread: no option, title or accessory reaches Slack; a tap still answers it
	k.contracts["c9"] = &kami.Contract{ID: "c9", RunID: "r9", Kind: "choice", Title: "Keep the draft?", Options: []string{"keep", "redo"}, Status: "open"}
	a.st.Threads["c9"] = &thread{TS: "300.5", Thread: "300.1", Text: "Keep the draft?", Buttons: true}
	blocks := contractBlocks("Keep the draft?", "c9", []string{"keep", "redo"}, "keep", true)
	blocks = append(blocks, slack.NewSectionBlock(slack.NewTextBlockObject(slack.MarkdownType, "x", false, false), nil,
		slack.NewAccessory(slack.NewButtonBlockElement("acc", "accessory-secret", slack.NewTextBlockObject(slack.PlainTextType, "accessory-secret", false, false)))))
	if _, _, err := a.post(ctx, entry{ThreadTS: "300.1", Text: "Keep the draft?"}, blocks); err != nil {
		t.Fatal(err)
	}
	p = s.of("chat.postMessage")
	raw := p[len(p)-1].Get("blocks")
	for _, leak := range []string{"keep", "redo", "draft", "accessory-secret"} {
		if strings.Contains(raw, leak) {
			t.Fatalf("%q leaked: %s", leak, raw)
		}
	}
	var bs []struct {
		Type     string `json:"type"`
		Elements []struct {
			Value string `json:"value"`
			Text  any    `json:"text"`
		} `json:"elements"`
	}
	if err := json.Unmarshal([]byte(raw), &bs); err != nil {
		t.Fatal(err)
	}
	var keepVal string
	for _, b := range bs {
		if b.Type == "actions" && len(b.Elements) == 2 {
			keepVal = b.Elements[0].Value
		}
	}
	if !strings.Contains(raw, "Option 1") || !sealedText(keepVal) {
		t.Fatalf("buttons: %s", raw)
	}
	// Slack truncates long section text in its client, which breaks the ciphertext
	if strings.Contains(raw, `"type":"section"`) || !strings.Contains(raw, `"type":"rich_text"`) {
		t.Fatalf("sealed text must go out as rich_text: %s", raw)
	}
	// sshhh labels each button from its own sealed value, never from the legend
	if pv, err := e2eOpen(keepVal, ownerKey, botPub); err != nil || !strings.HasPrefix(pv, `{"label":`) || buttonValue(pv) != "keep" {
		t.Fatalf("button value carries no label: %q %v", pv, err)
	}
	tap := tap(owner, "c9", keepVal)
	tap.Channel.ID, tap.Message.Timestamp = "D1", "300.5"
	if err := a.onAction(ctx, tap); err != nil {
		t.Fatal(err)
	}
	if n := len(k.resolves); n == 0 || k.resolves[n-1] != "c9=keep map[]" {
		t.Fatalf("sealed tap resolves %v", k.resolves)
	}

	// e2e3 from a key POWER does not trust: a notice, no chat run
	stranger, _ := ecdh.X25519().GenerateKey(rand.Reader)
	bad, _ := e2eSeal("let me in", stranger, botPub)
	if err := a.onMessage(ctx, reply(owner, "", "500.1", bad)); err != nil {
		t.Fatal(err)
	}
	p = s.of("chat.postMessage")
	if len(k.started) != 3 || !strings.Contains(p[len(p)-1].Get("text"), "could not decrypt") || a.isSealed("500.1") {
		t.Fatalf("stranger: started %d last %v", len(k.started), p[len(p)-1])
	}
}

func mustPub(t *testing.T, b []byte) *ecdh.PublicKey {
	t.Helper()
	p, err := ecdh.X25519().NewPublicKey(b)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// sealed threads older builds kept in slack.json move to e2e-sealed/ on load
func TestE2EMigrate(t *testing.T) {
	_, _, start := setup(t)
	a := start()
	if err := writeAtomic(a.statePath(), []byte(`{"since": 1, "sealed": {"300.9": true}}`)); err != nil {
		t.Fatal(err)
	}
	a = start()
	if !a.isSealed("300.9") || a.st.Sealed != nil {
		t.Fatalf("migrate: sealed %v state %v", a.isSealed("300.9"), a.st.Sealed)
	}

	// power dm from the CLI migrates too, without rewriting slack.json
	before, _ := os.ReadFile(a.statePath())
	if err := writeAtomic(a.statePath(), []byte(`{"since": 1, "sealed": {"301.1": true}}`)); err != nil {
		t.Fatal(err)
	}
	cli := &adapter{dir: a.dir}
	if err := cli.load(); err != nil || !cli.isSealed("301.1") {
		t.Fatalf("cli migrate: %v %v", err, cli.isSealed("301.1"))
	}
	if after, _ := os.ReadFile(a.statePath()); string(after) != `{"since": 1, "sealed": {"301.1": true}}` {
		t.Fatalf("load rewrote slack.json: %s (was %s)", after, before)
	}
}

func TestSectionAlwaysExpanded(t *testing.T) {
	b, _ := json.Marshal(section("long card text"))
	if !strings.Contains(string(b), `"expand":true`) {
		t.Fatalf("section would be cut by Slack: %s", b)
	}
}

func TestCardBudget(t *testing.T) {
	ctx := context.Background()
	_, s, start := setup(t)
	a := start()
	ownerKey, _ := ecdh.X25519().GenerateKey(rand.Reader)
	if _, err := e2eSetup(a.dir, base64.StdEncoding.EncodeToString(ownerKey.PublicKey().Bytes())); err != nil {
		t.Fatal(err)
	}
	var err error
	if a.e2e, err = loadSealer(a.dir); err != nil {
		t.Fatal(err)
	}
	a.e2e.psk = nil // an e2e.json from before the psk: the e2e3/e2e4 forms
	report := strings.Repeat("a whole report ", 40)
	for i, form := range []string{"plain", "pair", "kana", ""} {
		thread := fmt.Sprintf("50%d.1", i)
		if form != "plain" {
			a.markSealed(thread, form)
		}
		root := link{thread: thread, workflow: "goal", root: "g" + thread}
		for n := range 40 {
			text := fmt.Sprintf("%d %s", n, report)
			if n >= 35 {
				text = "🗂 filing!"
			}
			if err := a.onCard(ctx, root.root, root, kami.Event{Run: root.root, Type: "run.say"}, "goal", text); err != nil {
				t.Fatal(err)
			}
		}
		ups := s.of("chat.update")
		sent := ups[len(ups)-1].Get("text")
		plain, ok := a.unseal(sent, "bot")
		if !ok || utf8.RuneCountInString(sent) > 3000 || len(sent) > 3996 || (form != "plain") != (plain != sent) {
			t.Fatalf("%q: %d runes, %d bytes sent (sealed %v)", form, utf8.RuneCountInString(sent), len(sent), plain != sent)
		}
		if !strings.HasPrefix(plain, "*POWER's status card*") || !strings.Contains(plain, "• …\n") || !strings.Contains(plain, "• 🗂 filing! ×5\n") ||
			!strings.Contains(plain, "• 34 a whole report") || strings.Contains(plain, report) || len(a.st.Cards[root.root].Lines) != 40 {
			t.Fatalf("%q card:\n%s", form, plain)
		}
	}
}

// A run of a seal_kekkai kekkai (life) with no thread yet opens a sealed thread, its contracts
// and milestones there stay sealed, and a post that would leave in plaintext is refused.
func TestE2ESealKekkai(t *testing.T) {
	ctx := context.Background()
	k, s, start := setup(t)
	a := start()
	ownerKey, _ := ecdh.X25519().GenerateKey(rand.Reader)
	if _, err := e2eSetup(a.dir, base64.StdEncoding.EncodeToString(ownerKey.PublicKey().Bytes())); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(e2ePath(a.dir))
	var keys e2eKeys
	json.Unmarshal(raw, &keys)
	keys.SealKekkai = []string{"life"}
	raw, _ = json.Marshal(keys)
	os.WriteFile(e2ePath(a.dir), raw, 0o600)
	if _, err := e2eSetup(a.dir, ""); err != nil { // re-running setup keeps the list
		t.Fatal(err)
	}
	var err error
	if a.e2e, err = loadSealer(a.dir); err != nil || !a.e2e.kekkai["life"] {
		t.Fatalf("sealer: %v %v", a.e2e, err)
	}
	a.e2e.psk = nil // an e2e.json from before the psk: the e2e3/e2e4 forms
	k.mu.Lock()
	k.runs["rlife"] = map[string]any{"id": "rlife", "workflow": "daily", "kekkai": "life", "vars": map[string]any{}}
	k.runs["rwork"] = map[string]any{"id": "rwork", "workflow": "morning", "kekkai": "work", "vars": map[string]any{}}
	k.mu.Unlock()

	// a sealed kekkai's run in a plaintext thread shows no status line; another kekkai's run there does
	k.mu.Lock()
	k.runs["rls"] = map[string]any{"id": "rls", "workflow": "daily", "kekkai": "life", "vars": map[string]any{"thread_ts": "650.1"}}
	k.runs["rws"] = map[string]any{"id": "rws", "workflow": "morning", "kekkai": "work", "vars": map[string]any{"thread_ts": "650.1"}}
	k.mu.Unlock()
	a.status(ctx, kami.Event{Type: "worker.started", Run: "rls", Data: map[string]any{"state": "secret"}})
	a.status(ctx, kami.Event{Type: "worker.started", Run: "rws", Data: map[string]any{"state": "x"}})
	if st := s.of("assistant.threads.setStatus"); len(st) != 1 || st[0].Get("status") != "is running morning · x…" {
		t.Fatalf("status in sealed kekkai = %v", st)
	}

	// the cron run's first post (a script's `power dm`): a sealed new root, in pair form
	a.run = "rlife"
	_, root, err := a.post(ctx, entry{Text: "☀️ daily: the secret plan"}, nil)
	a.run = ""
	p := s.of("chat.postMessage")
	pb, _ := e2eDecode(p[len(p)-1].Get("text"))
	if pt, _, _, oerr := e2ePairOpen(pb, a.e2e.me, ownerKey.PublicKey(), a.e2e.psk); err != nil || oerr != nil || pt != "☀️ daily: the secret plan" || !a.isSealed(root) || a.sealedForm(root) != "pair" {
		t.Fatalf("root %v: %q %v %v sealed %v", err, pt, oerr, p[len(p)-1], a.isSealed(root))
	}

	// a contract of a thread-less life run (serve passes the run id): sealed too
	if _, _, err := a.post(ctx, entry{Kind: "contract", Text: "secret question", RunID: "rlife"}, nil); err != nil {
		t.Fatal(err)
	}
	p = s.of("chat.postMessage")
	if got := p[len(p)-1].Get("text"); strings.Contains(got, "secret") || !sealedText(got) {
		t.Fatalf("contract leaked: %q", got)
	}

	// another kekkai's thread-less run stays plaintext, as before
	a.run = "rwork"
	a.post(ctx, entry{Text: "work plan"}, nil)
	a.run = ""
	p = s.of("chat.postMessage")
	if got := p[len(p)-1].Get("text"); got != "work plan" {
		t.Fatalf("work run sealed: %q", got)
	}

	// once the life run has a thread, posts there are sealed
	k.mu.Lock()
	k.runs["rlife"]["vars"] = map[string]any{"thread_ts": root}
	k.mu.Unlock()
	a.post(ctx, entry{ThreadTS: root, Text: "milestone secret", RunID: "rlife"}, nil)
	p = s.of("chat.postMessage")
	if got := p[len(p)-1].Get("text"); strings.Contains(got, "secret") || !sealedText(got) {
		t.Fatalf("milestone leaked: %q", got)
	}

	// a long post goes out as parts, each sealed and short enough that Slack does not cut it
	long := strings.Repeat("ligne secrète, assez longue pour compter\n", 220)
	n0 := len(s.of("chat.postMessage"))
	if _, _, err := a.post(ctx, entry{ThreadTS: root, Text: long, RunID: "rlife"}, nil); err != nil {
		t.Fatal(err)
	}
	var joined string
	for _, m := range s.of("chat.postMessage")[n0:] {
		got := m.Get("text")
		b, _ := e2eDecode(got)
		pt, _, _, err := e2ePairOpen(b, a.e2e.me, ownerKey.PublicKey(), a.e2e.psk)
		if err != nil || utf8.RuneCountInString(got) > 4000 || m.Get("thread_ts") != root {
			t.Fatalf("part: %v, %d runes, thread %q", err, utf8.RuneCountInString(got), m.Get("thread_ts"))
		}
		joined += pt
	}
	if parts := len(s.of("chat.postMessage")) - n0; parts < 2 || joined != long {
		t.Fatalf("%d parts, joined back %v", parts, joined == long)
	}

	// refused, never sent: a life run posting to another channel or into a plaintext thread
	n := len(s.of("chat.postMessage"))
	a.run = "rlife"
	_, _, errC := a.post(ctx, entry{Channel: "C9", Text: "secret elsewhere"}, nil)
	_, _, errT := a.post(ctx, entry{ThreadTS: "400.1", Text: "secret in plain thread"}, nil)
	a.run = ""
	if errC == nil || errT == nil || len(s.of("chat.postMessage")) != n {
		t.Fatalf("plaintext not refused: %v %v posts %d→%d", errC, errT, n, len(s.of("chat.postMessage")))
	}
}

// A reply in a thread owned by an active run of another kekkai (a life check-in) goes to that
// kekkai: queued while its run is not listening, never a work chat, delivered once it waits.
func TestRouteOtherKekkai(t *testing.T) {
	ctx := context.Background()
	k, _, start := setup(t)
	a := start()
	k.mu.Lock()
	k.runs["rlife"] = map[string]any{"id": "rlife", "workflow": "spec", "kekkai": "life", "vars": map[string]any{"thread_ts": "800.1"}}
	k.runs["rother"] = map[string]any{"id": "rother", "workflow": "x", "kekkai": "other", "vars": map[string]any{"thread_ts": "900.1"}}
	k.waitIn = map[string]string{}
	k.mu.Unlock()
	ownerKey, _ := ecdh.X25519().GenerateKey(rand.Reader)
	ownerPub := ownerKey.PublicKey().Bytes()
	if _, err := e2eSetup(a.dir, base64.StdEncoding.EncodeToString(ownerPub)); err != nil {
		t.Fatal(err)
	}
	var err error
	if a.e2e, err = loadSealer(a.dir); err != nil {
		t.Fatal(err)
	}
	a.e2e.psk = nil // an e2e.json from before the psk: the e2e3/e2e4 forms
	a.e2e.kekkai = map[string]bool{"life": true}
	a.markSealed("800.1", "pair")
	a.markSealed("900.1", "pair")
	// a kekkai not in seal_kekkai claiming a thread (its worker set thread_ts) gets nothing
	if kek, err := a.threadKekkai("900.1"); err != nil || kek != "work" {
		t.Fatalf("untrusted kekkai got the thread: %q %v", kek, err)
	}
	// a plaintext thread is never handed to life, even with a life run on it
	k.runs["rlife"]["vars"] = map[string]any{"thread_ts": "950.1"}
	if kek, _ := a.threadKekkai("950.1"); kek != "work" {
		t.Fatalf("plaintext thread routed to %q", kek)
	}
	k.runs["rlife"]["vars"] = map[string]any{"thread_ts": "800.1"}
	if err := a.onMessage(ctx, reply(owner, "800.1", "800.2", ownerPair(t, "the deliverable is a PR", ownerKey, a.e2e.me.PublicKey(), time.Now()))); err != nil {
		t.Fatal(err)
	}
	if len(k.started) != 0 || len(a.st.Queue["800.1"]) != 1 || k.signals[len(k.signals)-1]["kekkai"] != "life" {
		t.Fatalf("not listening: started %v queue %v signals %v", k.started, a.st.Queue, k.signals)
	}
	k.mu.Lock()
	k.waitIn["800.1"] = "life"
	k.mu.Unlock()
	if err := a.route(ctx, "800.1"); err != nil {
		t.Fatal(err)
	}
	if len(k.started) != 0 || len(a.st.Queue["800.1"]) != 0 {
		t.Fatalf("listening: started %v queue %v", k.started, a.st.Queue)
	}
}

// A reply in a sealed thread whose life runs have all ended reopens the newest one that takes
// replies (checkin:reply, in its sessions); it never reaches the work chat. With no such
// workflow the owner is told and nothing starts.
func TestReopenEndedThread(t *testing.T) {
	ctx := context.Background()
	k, s, start := setup(t)
	a := start()
	ownerKey, _ := ecdh.X25519().GenerateKey(rand.Reader)
	if _, err := e2eSetup(a.dir, base64.StdEncoding.EncodeToString(ownerKey.PublicKey().Bytes())); err != nil {
		t.Fatal(err)
	}
	var err error
	if a.e2e, err = loadSealer(a.dir); err != nil {
		t.Fatal(err)
	}
	a.e2e.psk = nil // an e2e.json from before the psk: the e2e3/e2e4 forms
	a.e2e.kekkai = map[string]bool{"life": true, "scout": true}
	k.mu.Lock()
	k.runs["r1"] = map[string]any{"id": "r1", "workflow": "checkin", "kekkai": "life", "status": "done",
		"vars": map[string]any{"thread_ts": "800.1"}, "sessions": map[string]any{"talk": "claude:s-old"}}
	k.runs["r2"] = map[string]any{"id": "r2", "workflow": "deliver", "kekkai": "life", "status": "done", "vars": map[string]any{"thread_ts": "800.1"}}
	k.runs["r3"] = map[string]any{"id": "r3", "workflow": "daily", "kekkai": "scout", "status": "done", "vars": map[string]any{"thread_ts": "900.1"}}
	k.mu.Unlock()
	a.markSealed("800.1", "pair")
	a.markSealed("900.1", "pair")

	// deliver (newest) takes no replies; checkin does, and resumes r1's session
	if err := a.onMessage(ctx, reply(owner, "800.1", "800.2", ownerPair(t, "inbody is done", ownerKey, a.e2e.me.PublicKey(), time.Now()))); err != nil {
		t.Fatal(err)
	}
	if len(k.started) != 1 || k.started[0]["kekkai"] != "life" || k.started[0]["workflow"] != "checkin" || k.started[0]["entry"] != "reply" || len(a.st.Queue["800.1"]) != 0 {
		t.Fatalf("not reopened: started %v queue %v", k.started, a.st.Queue)
	}
	in := k.started[0]["inputs"].(map[string]any)
	if in["text"] != "inbody is done" || in["thread_ts"] != "800.1" || in["kami_sessions"].(map[string]any)["talk"] != "claude:s-old" {
		t.Fatalf("inputs %v", in)
	}

	// scout has no workflow taking replies: told, dropped, and no work chat starts
	n := len(s.of("chat.postMessage"))
	if err := a.onMessage(ctx, reply(owner, "900.1", "900.2", ownerPair(t, "more trends", ownerKey, a.e2e.me.PublicKey(), time.Now()))); err != nil {
		t.Fatal(err)
	}
	if len(k.started) != 1 || len(a.st.Queue["900.1"]) != 0 || len(s.of("chat.postMessage")) != n+1 {
		t.Fatalf("scout: started %v queue %v posts %d→%d", k.started, a.st.Queue, n, len(s.of("chat.postMessage")))
	}
}

// TestE2EPQ: with a psk POWER speaks only the pq form, and refuses the older ones from the owner.
func TestE2EPQ(t *testing.T) {
	ctx := context.Background()
	k, s, start := setup(t)
	a := start()
	ownerKey, _ := ecdh.X25519().GenerateKey(rand.Reader)
	if _, err := e2eSetup(a.dir, base64.StdEncoding.EncodeToString(ownerKey.PublicKey().Bytes())); err != nil {
		t.Fatal(err)
	}
	var err error
	if a.e2e, err = loadSealer(a.dir); err != nil || len(a.e2e.psk) != 32 {
		t.Fatalf("setup makes a psk: %v %v", a.e2e, err)
	}
	psk, bot := a.e2e.psk, a.e2e.me.PublicKey()
	ownerSeal := func(b0 byte, text string, psk []byte) string {
		nonce := make([]byte, 16)
		rand.Read(nonce)
		head := concat([]byte{b0}, nonce)
		key, err := pairKey(ownerKey, bot, b0, nonce, ownerKey.PublicKey().Bytes(), bot.Bytes(), psk)
		if err != nil {
			t.Fatal(err)
		}
		g, _ := pairGCM(key)
		ts := make([]byte, 4)
		binary.BigEndian.PutUint32(ts, uint32(time.Now().Unix()))
		return toKana(concat(g.Seal(head, make([]byte, 12), concat(ts, []byte(text)), head), make([]byte, 16)))
	}

	// the owner opens a new sealed thread in pq: the chat gets the plaintext, the reply is pq
	if err := a.onMessage(ctx, reply(owner, "", "700.1", ownerSeal(pqOwner, "pq hello", psk))); err != nil {
		t.Fatal(err)
	}
	if len(k.started) != 1 || k.started[0]["inputs"].(map[string]any)["text"] != "pq hello" || a.sealedForm("700.1") != "pq" {
		t.Fatalf("started %v form %q", k.started, a.sealedForm("700.1"))
	}
	if _, _, err := a.post(ctx, entry{Kind: "followup", ThreadTS: "700.1", Text: "pq reply"}, nil); err != nil {
		t.Fatal(err)
	}
	p := s.of("chat.postMessage")
	b, _ := e2eDecode(p[len(p)-1].Get("text"))
	if pt, _, _, err := e2ePairOpen(b, a.e2e.me, ownerKey.PublicKey(), psk); err != nil || b[0] != pqPeer || pt != "pq reply" {
		t.Fatalf("reply not pq: %x %q %v", b[0], pt, err)
	}
	if _, _, _, err := e2ePairOpen(b, a.e2e.me, ownerKey.PublicKey(), make([]byte, 32)); err == nil {
		t.Fatal("pq opened without the right psk: X25519 alone must not be enough")
	}

	// an e2e4 pair or e2e3 message from the owner's key is refused: anyone who breaks X25519 could write it
	for _, old := range []string{ownerSeal(pairOwner, "old pair", nil), func() string { c, _ := e2eSeal("old e2e3", ownerKey, ownerKey.PublicKey(), bot); return c }()} {
		if err := a.onMessage(ctx, reply(owner, "700.1", "700.2", old)); err != nil {
			t.Fatal(err)
		}
		if len(k.started) != 1 {
			t.Fatalf("old form accepted: %v", k.started)
		}
	}
}
