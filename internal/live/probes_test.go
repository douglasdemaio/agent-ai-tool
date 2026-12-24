package live

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestProbeAgentsAreIdentifiedByIDNotByTheNameTheyChose(t *testing.T) {
	if !IsProbeAgent("Ax1YCpc9L35TRAHgGN5CUjPe3BxT6bVsjq2xci5hPCgV") {
		t.Error("a registered probe agent is not recognised as one")
	}
	if IsProbeAgent("not-a-probe") {
		t.Error("an unknown agent was claimed as ours")
	}
	if len(ProbeAgents) != 36 {
		t.Errorf("ProbeAgents has %d entries, want the 36 confirmed test agents", len(ProbeAgents))
	}
}

func TestEveryConfirmedTestTradeIsLabelled(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "content", "live-receipts.json"))
	if err != nil {
		t.Fatal(err)
	}
	var snapshot struct {
		Response ReceiptsResponse `json:"response"`
	}
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Response.Receipts) == 0 {
		t.Fatal("the committed receipts snapshot has no receipts to check")
	}
	for _, receipt := range snapshot.Response.Receipts {
		if receipt.Claims == nil {
			t.Fatalf("receipt %s carries no claims", receipt.TradeID)
		}
		if !IsProbeTrade(receipt.Claims) {
			t.Errorf("confirmed test trade %s (%s -> %s) is not labelled as ours",
				receipt.TradeID, receipt.Claims.Trade.Buyer, receipt.Claims.Trade.Seller)
		}
	}

	agentsRaw, err := os.ReadFile(filepath.Join("..", "..", "content", "live-vtessera.json"))
	if err != nil {
		t.Fatal(err)
	}
	var agentsSnapshot struct {
		Response AgentsResponse `json:"response"`
	}
	if err := json.Unmarshal(agentsRaw, &agentsSnapshot); err != nil {
		t.Fatal(err)
	}
	if len(agentsSnapshot.Response.Agents) != len(ProbeAgents) {
		t.Errorf("the snapshot has %d agents, ProbeAgents has %d",
			len(agentsSnapshot.Response.Agents), len(ProbeAgents))
	}
	for _, agent := range agentsSnapshot.Response.Agents {
		if !IsProbeAgent(agent.ID) {
			t.Errorf("confirmed test agent %s is not in ProbeAgents", agent.ID)
		}
	}
}

func TestAnEmptyMetricsResponseClaimsNothingAboutWhoIsTrading(t *testing.T) {
	empty := MetricsResponse{}
	if empty.AllProbes() {
		t.Error("a response with no agent rows cannot say every agent is ours")
	}
	if empty.AnyProbes() {
		t.Error("a response with no agent rows cannot say one of ours traded")
	}
}

func TestAProbeInTheMixMarksTheWholeResponseAsIncludingTests(t *testing.T) {
	mixed := MetricsResponse{Agents: []AgentUsage{
		{AgentID: "outside-agent", Delivered: 4},
		{AgentID: ProbeAgents[0], Delivered: 2},
	}}
	if mixed.AllProbes() {
		t.Error("a response containing an outside agent is not test-only")
	}
	if !mixed.AnyProbes() {
		t.Error("a response containing one of ours must say so, since the totals include it")
	}
}
