package privacy

import (
	"bytes"
	"context"
	"testing"

	"github.com/QuantumNous/astrlink/core/contract"
)

func TestRegexDetectsMainlandIDsPhonesAndUnionPayCards(t *testing.T) {
	const id = "11010519491231002X"
	value := "身份证 " + id + " 手机 13800138000 卡 6222021234567890123 无效 110105194912310021"
	findings, err := NewRegexDetector().Detect(context.Background(), DetectInput{
		Segments: []Segment{{Path: "/prompt", Value: value}},
	})
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[Kind][]string{}
	for _, finding := range findings {
		kinds[finding.Kind] = append(kinds[finding.Kind], value[finding.Start:finding.End])
	}
	if got := kinds[KindCnIDCard]; len(got) != 1 || got[0] != id {
		t.Fatalf("cn_id_card findings = %#v", got)
	}
	if got := kinds[KindPhone]; len(got) != 1 || got[0] != "13800138000" {
		t.Fatalf("phone findings = %#v", got)
	}
	if got := kinds[KindPaymentCard]; len(got) != 1 || got[0] != "6222021234567890123" {
		t.Fatalf("payment_card findings = %#v", got)
	}
	for _, finding := range findings {
		if got := value[finding.Start:finding.End]; got == "110105194912310021" {
			t.Fatalf("invalid check digit was detected")
		}
	}
}

func TestLocalModelPolicyPairsIdentityCardChecksumRule(t *testing.T) {
	engine, err := New(PolicyProviderFunc(func(context.Context, Scope) (Policy, error) {
		return Policy{}, nil
	}), DetectorFunc(func(context.Context, DetectInput) ([]Finding, error) {
		// The bundled model has no Chinese identity card label: it returns
		// nothing for this request, exactly as the field report observed.
		return nil, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	engine.derivationKey = testDerivationKey(0)
	rules := map[Kind]KindRule{}
	for _, rule := range contract.DefaultPrivacyKindRules() {
		if rule.Kind == string(KindEmail) {
			continue
		}
		rules[Kind(rule.Kind)] = KindRule{Enabled: rule.Enabled, Style: rule.Style, Notify: rule.Notify}
	}
	rules[KindCnIDCard] = KindRule{Enabled: true, Style: contract.PlaceholderStyleToken}
	policy := Policy{
		Enabled:       true,
		Mode:          ModeLocalModel,
		LocalModelID:  testLocalModelID,
		MinConfidence: 0.9,
		Action:        ActionRedact,
		KindRules:     rules,
	}
	const id = "11010519491231002X"
	body := []byte(`{"model":"local","messages":[{"role":"user","content":"我的身份证号是 ` + id + `"}]}`)
	result, err := engine.Inspect(context.Background(), policy, contract.ProtocolOpenAIChat, body)
	if err != nil {
		t.Fatal(err)
	}
	if result.Decision != DecisionRedact {
		t.Fatalf("decision = %s, findings = %#v", result.Decision, result.Findings)
	}
	if len(result.Findings) != 1 || result.Findings[0].Kind != KindCnIDCard {
		t.Fatalf("findings = %#v", result.Findings)
	}
	if bytes.Contains(result.Body, []byte(id)) {
		t.Fatalf("identity card number remained in the upstream body: %s", result.Body)
	}
	if restored := RestorePlaceholders(result.Body, result.Redactions); !bytes.Contains(restored, []byte(id)) {
		t.Fatalf("restoration lost the identity card number: %s", restored)
	}
}
