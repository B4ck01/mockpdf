package lorem

import (
	"math/rand"
	"strings"
)

type Generator struct {
	rnd *rand.Rand
}

func New(seed int64) *Generator {
	return &Generator{rnd: rand.New(rand.NewSource(seed))}
}

func (g *Generator) IntBetween(min, max int) int {
	if max <= min {
		return min
	}

	return min + g.rnd.Intn(max-min+1)
}

func (g *Generator) Permutation(n int) []int {
	return g.rnd.Perm(n)
}

func (g *Generator) Paragraph(sentenceCount, minWords, maxWords int) string {
	if sentenceCount < 1 {
		sentenceCount = 1
	}

	sentences := make([]string, 0, sentenceCount)
	for i := 0; i < sentenceCount; i++ {
		sentences = append(sentences, g.Sentence(minWords, maxWords))
	}

	return strings.Join(sentences, " ")
}

func (g *Generator) Sentence(minWords, maxWords int) string {
	if minWords < 3 {
		minWords = 3
	}
	if maxWords < minWords {
		maxWords = minWords
	}

	wordCount := g.IntBetween(minWords, maxWords)
	words := make([]string, 0, wordCount)
	commaIndex := -1
	if wordCount > 8 && g.rnd.Intn(2) == 0 {
		commaIndex = g.IntBetween(3, wordCount-3)
	}

	for i := 0; i < wordCount; i++ {
		word := vocabulary[g.rnd.Intn(len(vocabulary))]
		if i == commaIndex {
			word += ","
		}
		words = append(words, word)
	}

	sentence := strings.Join(words, " ")
	return capitalize(sentence) + "."
}

func capitalize(value string) string {
	if value == "" {
		return value
	}

	return strings.ToUpper(value[:1]) + value[1:]
}

var vocabulary = []string{
	"lorem", "ipsum", "dolor", "sit", "amet", "consectetur", "adipiscing", "elit",
	"integer", "tempus", "massa", "vitae", "lectus", "viverra", "elementum", "nullam",
	"gravida", "nisi", "sapien", "ornare", "blandit", "curabitur", "hendrerit", "porta",
	"phasellus", "dictum", "morbi", "fringilla", "turpis", "fermentum", "aliquam", "erat",
	"proin", "mattis", "nibh", "sollicitudin", "lobortis", "tellus", "dapibus", "mauris",
	"facilisis", "pulvinar", "iaculis", "praesent", "tincidunt", "suscipit", "congue",
	"vehicula", "platea", "habitasse", "faucibus", "accumsan", "auctor", "posuere",
	"efficitur", "justo", "vivamus", "commodo", "metus", "semper", "aptent", "taciti",
	"sociosqu", "litora", "torquent", "per", "conubia", "nostra", "inceptos", "himenaeos",
	"maecenas", "maximus", "facilisi", "rhoncus", "etiam", "ultrices", "rutrum", "finibus",
	"sem", "pellentesque", "volutpat", "cursus", "nam", "imperdiet", "egestas", "duis",
	"interdum", "nisl", "sodales", "odio", "ullamcorper", "tristique", "feugiat", "arcu",
}
