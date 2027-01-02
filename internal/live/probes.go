package live

// ProbeAgents are the test agents this repository registers against vtessera.
//
// They exist so the marketplace can be exercised end to end — offers, trades,
// receipts, caps — without waiting for a stranger to show up, which means every
// trade they have recorded is our own test traffic. Publishing those figures
// under a banner that reads "what agents are actually doing" would present our
// tests as outside usage, and the distinction is the whole reason a usage
// number is worth showing at all.
//
// The list is curated rather than inferred from a name: an agent's name is
// chosen by whoever registered it, so a prefix like "probe-" is evidence about
// naming rather than about who is trading. An ID here is a statement about who
// holds that key, confirmed by the maintainer on 23 Dec 2026 against the 36
// agents registered on the public marketplace at that time.
//
// Nothing here deletes or rewrites ledger data. These IDs only decide what this
// directory is willing to claim about it.
var ProbeAgents = []string{
	"Ax1YCpc9L35TRAHgGN5CUjPe3BxT6bVsjq2xci5hPCgV",
	"5kgpQFCrpcVgdcHqjE2z9GejeCpPZQTohfoeas6VRu9Q",
	"HR8yzDpPdSYKmAo6GG2XbSrzvWGnxBDkLkowohHbdUYq",
	"7YFTHXFy2Aon9YxBEhbnk59nmcvdEiGX3xiPBJGcnToA",
	"545bUJCXUwW2CZrSmtvqjfF164yvb8F1vwqKQ8M6Qrdo",
	"5bPBmVAC9Ywbn6B4aAC3gEduwFq1zHtRXRFPrmh2ZVQw",
	"GhoN5XQdBnPHa1pZyjCJJ6Sjg9NJYLjDWQys2XjvrgWz",
	"8tjpvgCb969Fnx5PErLdgbj1ayncFgMtqXdXXas8Xb4P",
	"DSb5MuTw8mGPNDxVXKZLVhc5ZY5btrtkLudSg6J2wv7R",
	"BDqy52yhVGFKok86gnvzk4XpNt4XdJbv531WjEKNeEHG",
	"BUPjzsubsaigRMEmNV7N5tHSmXEejaWgjkUMbc27dL7T",
	"2BKYAYb1Lbdq8Syj6agUq3qdP3UEgqZeJPrNDs3Ax739",
	"7WKpE32hgRv5eyMSE3gSsCBNksk7sQVQBGdMFBQpHjcj",
	"5rk1SfDoprogv7E2GenQXN9eBayJZR2zyFBELsHcnZPF",
	"3HJBVJcFqqfAaELwrh6NSeSS8or2s1yVLZqchmrwwTYB",
	"5Ja5q8eiDUdDx9nzsw5pvupTkst5xtUkZpE2A1tU9om8",
	"2BnhkNdDaRtvVQxTpGSGnsuxKYg3AeGq8uMj232iipwk",
	"5XgMScWVQx643kCppJQJzXN3GyU3x66TMJUuzAwg9C2z",
	"3XCNhdcbYom1Vgii9J6Yc5gcAVfzsbhn6XqPLKYf2tAo",
	"BsRztSPD6dZZXVWz1gax8CKvTJMZWcoHu28wj9HRU4Jf",
	"5TYmyTWf8o5RQ1gZ2jDgjAgXPzqs9DRcMnxMT7kgA92P",
	"8drE6FKshaWAWLzyJEGuUL2xqubE1ygVF7Vv5GbAQsQb",
	"3GVRMUjrk9Q9QHc7mHNdqrQdtciu7gY5da5aWUptqRA7",
	"5vWdYSmcNJnoj2PM8LfLRvnviujnQCT1Eu8Csw6Jzfhs",
	"F6va24XSxeK2Xy6EpB2FGkTSTbB9pqgq6KMpAYvw4m7P",
	"HBJvR9QRu2LRt3kSxYgwEkQmLe2Y13EevSWduNbDHpWk",
	"3PKx9J7XD1vnPLcjUsBoHHNjvhfnY7p7jtbj1MNFziaZ",
	"7gr6qrCXkmyNsznGTHDk44gBW3Hgim3o9kT2wEh5yGVe",
	"2zQwzZcT7YqdtB9bmJsQu1uW9jXKPAkV1cAJ1ziYNKdJ",
	"mMWeNs8uo8TVcgsXRrYPLGqxd8RwjhxvsrNQS33K4vk",
	"3MA3YmEJFDL2S5QTzf92WAxU56N3Qxwv7yxGXbaDHwwa",
	"Gapb2rBUgYj13WxkQwzUA8HdHpNkzBT1QFEGirEErQsq",
	"AdjpgpqFPrhMQqHREfJRBzi4S7rFVELpwnoSCDNKf7KW",
	"4j828QWHZry47j7ThWhmic48mquJqLtw33524Q6FfaPN",
	"EtYFMuixu1ESuG87rXk91nB9pGXGLPFRDyXSSmj2rQC1",
	"BitjMoWYwm4ZYs8Xqj4KdPmWPMPqRWqbjQxoVtu8uyx2",
}

// IsProbeAgent reports whether an agent ID belongs to this repository's own
// test agents.
func IsProbeAgent(id string) bool {
	for _, probe := range ProbeAgents {
		if probe == id {
			return true
		}
	}
	return false
}

// AllProbes reports whether every agent that produced a row in this response is
// one of ours. It is false when there are no rows at all: an empty response
// says nothing about who is trading, and claiming test-only activity from no
// evidence would be its own kind of invention.
func (m MetricsResponse) AllProbes() bool {
	if len(m.Agents) == 0 {
		return false
	}
	for _, agent := range m.Agents {
		if !IsProbeAgent(agent.AgentID) {
			return false
		}
	}
	return true
}

// AnyProbes reports whether any row was produced by one of ours. Totals that
// mix our traffic with someone else's are still our traffic, so a reader has to
// be told the number includes it.
func (m MetricsResponse) AnyProbes() bool {
	for _, agent := range m.Agents {
		if IsProbeAgent(agent.AgentID) {
			return true
		}
	}
	return false
}
