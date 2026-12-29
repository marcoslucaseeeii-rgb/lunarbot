package bot

import (
	"sort"
	"strings"
)

const (
	// Commands described in full in the prompt; the rest are listed by name.
	lunarDetailedCommands = 12
	// Groq's on-demand tier caps a request by tokens per minute.
	groqHistoryTurns = 8
)

// relevantCommandCatalog keeps the prompt small. Sending every description cost
// about 48k characters per message, which burned the Gemini quota, made Groq
// reject every request and buried the conversation under the command list.
func (c *Client) relevantCommandCatalog(accessProfile, body string) string {
	full := c.commandCatalog()
	if full == "" {
		return ""
	}
	query := lunarMemoryTokens(body)
	type ranked struct {
		line  string
		score int
	}
	var matches []ranked
	var names []string
	for _, line := range strings.Split(full, "\n") {
		name, _, _ := strings.Cut(line, " ")
		names = append(names, name)
		head, details, _ := strings.Cut(line, " — ")
		score := 0
		headTokens, detailTokens := lunarMemoryTokens(head), lunarMemoryTokens(details)
		for token := range query {
			if _, ok := headTokens[token]; ok {
				score += 5
			}
			if _, ok := detailTokens[token]; ok {
				score++
			}
		}
		if score > 0 {
			matches = append(matches, ranked{line, score})
		}
	}
	sort.SliceStable(matches, func(i, j int) bool { return matches[i].score > matches[j].score })

	var b strings.Builder
	if strings.TrimSpace(accessProfile) != "" {
		b.WriteString("PERFIL DO FALANTE: " + accessProfile + "\n")
	}
	for _, m := range matches[:min(len(matches), lunarDetailedCommands)] {
		b.WriteString(m.line + "\n")
	}
	b.WriteString("TODOS OS COMANDOS (só os nomes): " + strings.Join(names, " "))
	return b.String()
}

func lastTurns(hist []struct{ Role, Text string }, n int) []struct{ Role, Text string } {
	if len(hist) > n {
		return hist[len(hist)-n:]
	}
	return hist
}
