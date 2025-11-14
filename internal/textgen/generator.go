package textgen

import (
	"math/rand"
	"strings"
	"time"
)

// DifficultyLevel represents the difficulty of generated text
type DifficultyLevel int

const (
	Beginner DifficultyLevel = iota
	Easy
	Medium
	Hard
)

// Language represents the language for text generation
type Language int

const (
	English Language = iota
	Hebrew
	Russian
)

// Generator generates typing practice text
type Generator struct {
	rng *rand.Rand
}

// NewGenerator creates a new text generator
func NewGenerator() *Generator {
	return &Generator{
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Generate creates practice text based on language, difficulty level and target length
func (g *Generator) Generate(language Language, difficulty DifficultyLevel, wordCount int) string {
	var words []string

	switch language {
	case English:
		words = g.generateEnglishText(difficulty, wordCount)
	case Hebrew:
		words = g.generateHebrewText(difficulty, wordCount)
	case Russian:
		words = g.generateRussianText(difficulty, wordCount)
	}

	return strings.Join(words, " ")
}

// generateEnglishText generates English text based on difficulty
func (g *Generator) generateEnglishText(difficulty DifficultyLevel, wordCount int) []string {
	switch difficulty {
	case Beginner:
		return g.generateBeginnerEnglish(wordCount)
	case Easy:
		return g.generateEasyEnglish(wordCount)
	case Medium:
		return g.generateMediumEnglish(wordCount)
	case Hard:
		return g.generateHardEnglish(wordCount)
	}
	return g.generateEasyEnglish(wordCount)
}

// generateBeginnerEnglish generates finger pair training patterns
func (g *Generator) generateBeginnerEnglish(wordCount int) []string {
	// Common finger pairs for English keyboard (home row and nearby keys)
	fingerPairs := [][]string{
		{"f", "j"}, // Index fingers home position
		{"d", "k"}, // Middle fingers home position
		{"s", "l"}, // Ring fingers home position
		{"a", ";"}, // Pinky fingers home position
		{"r", "u"}, // Index fingers upper row
		{"e", "i"}, // Middle fingers upper row
		{"w", "o"}, // Ring fingers upper row
		{"q", "p"}, // Pinky fingers upper row
		{"v", "m"}, // Index fingers lower row
		{"c", ","}, // Middle fingers lower row
		{"x", "."}, // Ring fingers lower row
		{"z", "/"}, // Pinky fingers lower row
	}

	// Select a random finger pair for this session
	pair := fingerPairs[g.rng.Intn(len(fingerPairs))]
	left := pair[0]
	right := pair[1]

	// Generate patterns with these two keys
	patterns := []string{}
	for i := 0; i < wordCount; i++ {
		pattern := g.generateFingerPairPattern(left, right)
		patterns = append(patterns, pattern)
	}

	return patterns
}

// generateFingerPairPattern creates a random pattern using two keys
func (g *Generator) generateFingerPairPattern(left, right string) string {
	length := 2 + g.rng.Intn(6) // Pattern length 2-7 characters
	var builder strings.Builder

	for i := 0; i < length; i++ {
		if g.rng.Float32() < 0.5 {
			builder.WriteString(left)
		} else {
			builder.WriteString(right)
		}
	}

	return builder.String()
}

// generateEasyEnglish generates text with common, simple English words
func (g *Generator) generateEasyEnglish(wordCount int) []string {
	easyWords := []string{
		"the", "be", "to", "of", "and", "a", "in", "that", "have", "I",
		"it", "for", "not", "on", "with", "he", "as", "you", "do", "at",
		"this", "but", "his", "by", "from", "they", "we", "say", "her", "she",
		"or", "an", "will", "my", "one", "all", "would", "there", "their", "what",
		"so", "up", "out", "if", "about", "who", "get", "which", "go", "me",
		"when", "make", "can", "like", "time", "no", "just", "him", "know", "take",
		"people", "into", "year", "your", "good", "some", "could", "them", "see", "other",
	}

	return g.selectRandomWords(easyWords, wordCount)
}

// generateMediumEnglish generates text with moderate complexity English words
func (g *Generator) generateMediumEnglish(wordCount int) []string {
	mediumWords := []string{
		"through", "because", "between", "important", "every", "different", "however", "question",
		"problem", "thought", "believe", "possible", "provide", "consider", "system", "develop",
		"result", "public", "another", "education", "national", "history", "increase", "student",
		"during", "change", "program", "several", "present", "without", "include", "society",
		"although", "similar", "project", "business", "personal", "government", "continue", "process",
		"experience", "individual", "research", "example", "political", "economic", "together", "available",
		"remember", "decision", "support", "opportunity", "activity", "current", "evidence", "particular",
		"situation", "financial", "community", "relationship", "response", "attention", "ability", "performance",
	}

	return g.selectRandomWords(mediumWords, wordCount)
}

// generateHardEnglish generates text with complex English words and punctuation
func (g *Generator) generateHardEnglish(wordCount int) []string {
	hardWords := []string{
		"sophisticated", "comprehensive", "nevertheless", "consequently", "significantly", "circumstances",
		"furthermore", "accomplishment", "characteristic", "responsibility", "organization", "extraordinary",
		"philosophical", "determination", "technological", "international", "understanding", "representation",
		"concentration", "accommodation", "administration", "environmental", "infrastructure", "consciousness",
		"revolutionary", "interpretation", "establishment", "collaboration", "acknowledgment", "recommendation",
		"implementation", "transformation", "communication", "investigation", "demonstration", "consideration",
		"distinguished", "qualification", "specification", "configuration", "appreciation", "contribution",
		"substantially", "predominantly", "traditionally", "particularly", "fundamentally", "simultaneously",
		"approximately", "exceptionally", "deliberately", "independently", "alternatively", "effectively",
	}

	words := g.selectRandomWords(hardWords, wordCount)

	// Add punctuation for hard difficulty (approximately every 8-12 words)
	for i := 0; i < len(words); i++ {
		if i > 0 && i%10 == 0 && g.rng.Float32() < 0.7 {
			// Add punctuation before this word
			punct := []string{",", ";", ":"}
			words[i-1] = words[i-1] + punct[g.rng.Intn(len(punct))]
		}
	}

	// Capitalize some words (sentence-like structure)
	for i := 0; i < len(words); i++ {
		if i == 0 || (i > 0 && strings.HasSuffix(words[i-1], ".")) {
			words[i] = strings.Title(words[i])
		}
	}

	return words
}

// selectRandomWords selects random words from a word list
func (g *Generator) selectRandomWords(wordList []string, count int) []string {
	result := make([]string, count)
	for i := 0; i < count; i++ {
		result[i] = wordList[g.rng.Intn(len(wordList))]
	}
	return result
}

// GetDifficultyName returns a human-readable name for difficulty level
func GetDifficultyName(level DifficultyLevel) string {
	switch level {
	case Beginner:
		return "Beginner"
	case Easy:
		return "Easy"
	case Medium:
		return "Medium"
	case Hard:
		return "Hard"
	default:
		return "Unknown"
	}
}

// GetDifficultyDescription returns a description of the difficulty level
func GetDifficultyDescription(level DifficultyLevel) string {
	switch level {
	case Beginner:
		return "Finger pair training (e.g. fj, dk)"
	case Easy:
		return "Common, simple words"
	case Medium:
		return "Moderate complexity words"
	case Hard:
		return "Complex words with punctuation"
	default:
		return ""
	}
}

// GetLanguageName returns a human-readable name for language
func GetLanguageName(lang Language) string {
	switch lang {
	case English:
		return "English"
	case Hebrew:
		return "Hebrew"
	case Russian:
		return "Russian"
	default:
		return "Unknown"
	}
}

// generateHebrewText generates Hebrew text based on difficulty
func (g *Generator) generateHebrewText(difficulty DifficultyLevel, wordCount int) []string {
	switch difficulty {
	case Beginner:
		return g.generateBeginnerHebrew(wordCount)
	case Easy:
		return g.generateEasyHebrew(wordCount)
	case Medium:
		return g.generateMediumHebrew(wordCount)
	case Hard:
		return g.generateHardHebrew(wordCount)
	}
	return g.generateEasyHebrew(wordCount)
}

// generateBeginnerHebrew generates finger pair training patterns for Hebrew keyboard
func (g *Generator) generateBeginnerHebrew(wordCount int) []string {
	// Hebrew keyboard finger pairs
	fingerPairs := [][]string{
		{"כ", "ל"}, // Index fingers home position
		{"י", "ח"}, // Middle fingers home position
		{"ש", "ך"}, // Ring fingers home position
		{"ף", "ן"}, // Pinky fingers home position (final forms)
		{"ר", "ו"}, // Index fingers upper row
		{"ק", "ה"}, // Middle fingers upper row
		{"א", "ע"}, // Ring fingers upper row
		{"ט", "מ"}, // Pinky fingers upper row
		{"ב", "נ"}, // Index fingers lower row
		{"ס", "צ"}, // Middle fingers lower row
		{"ד", "ת"}, // Ring fingers lower row
		{"ג", "ץ"}, // Pinky fingers lower row
	}

	pair := fingerPairs[g.rng.Intn(len(fingerPairs))]
	left := pair[0]
	right := pair[1]

	patterns := []string{}
	for i := 0; i < wordCount; i++ {
		pattern := g.generateFingerPairPattern(left, right)
		patterns = append(patterns, pattern)
	}

	return patterns
}

// generateEasyHebrew generates common Hebrew words
func (g *Generator) generateEasyHebrew(wordCount int) []string {
	easyWords := []string{
		"את", "של", "על", "לא", "זה", "אני", "הוא", "היא", "אנחנו", "הם",
		"יש", "אין", "כל", "גם", "עם", "אבל", "או", "כי", "מה", "מי",
		"איך", "למה", "איפה", "כאן", "שם", "עכשיו", "אז", "יום", "שנה", "זמן",
		"טוב", "רע", "גדול", "קטן", "חדש", "ישן", "יפה", "בית", "דרך", "עיר",
		"אדם", "ילד", "אישה", "איש", "חיים", "עבודה", "ספר", "מים", "אור", "לב",
	}
	return g.selectRandomWords(easyWords, wordCount)
}

// generateMediumHebrew generates moderate complexity Hebrew words
func (g *Generator) generateMediumHebrew(wordCount int) []string {
	mediumWords := []string{
		"משפחה", "ממשלה", "חברה", "תרבות", "חינוך", "בריאות", "כלכלה", "מדינה",
		"עתיד", "עבר", "הווה", "היסטוריה", "פוליטיקה", "טכנולוגיה", "מדע",
		"אמנות", "ספורט", "מוזיקה", "ספרות", "פילוסופיה", "דת", "חוק", "משפט",
		"אוניברסיטה", "בית ספר", "מורה", "תלמיד", "מחקר", "פרויקט", "תוכנית",
		"מערכת", "תהליך", "שינוי", "פיתוח", "התפתחות", "קהילה", "חברה", "אזרח",
	}
	return g.selectRandomWords(mediumWords, wordCount)
}

// generateHardHebrew generates complex Hebrew words
func (g *Generator) generateHardHebrew(wordCount int) []string {
	hardWords := []string{
		"אינטליגנציה", "אוניברסליות", "אינדיבידואליזם", "קונספטואלי", "פרספקטיבה",
		"אקזיסטנציאליזם", "פוסט-מודרניזם", "גלובליזציה", "קפיטליזם", "סוציאליזם",
		"קונסטיטוציה", "דמוקרטיה", "בירוקרטיה", "אוטוקרטיה", "מריטוקרטיה",
		"אוטונומיה", "הטרונומיה", "פלורליזם", "רלטיביזם", "אוניברסליזם",
		"אפיסטמולוגיה", "מתודולוגיה", "אידאולוגיה", "טרנספורמציה", "אינטגרציה",
	}

	words := g.selectRandomWords(hardWords, wordCount)

	// Add some punctuation for hard difficulty
	for i := 0; i < len(words); i++ {
		if i > 0 && i%10 == 0 && g.rng.Float32() < 0.5 {
			punct := []string{",", ";"}
			words[i-1] = words[i-1] + punct[g.rng.Intn(len(punct))]
		}
	}

	return words
}

// generateRussianText generates Russian text based on difficulty
func (g *Generator) generateRussianText(difficulty DifficultyLevel, wordCount int) []string {
	switch difficulty {
	case Beginner:
		return g.generateBeginnerRussian(wordCount)
	case Easy:
		return g.generateEasyRussian(wordCount)
	case Medium:
		return g.generateMediumRussian(wordCount)
	case Hard:
		return g.generateHardRussian(wordCount)
	}
	return g.generateEasyRussian(wordCount)
}

// generateBeginnerRussian generates finger pair training patterns for Russian keyboard
func (g *Generator) generateBeginnerRussian(wordCount int) []string {
	// Russian keyboard finger pairs (йцукен layout)
	fingerPairs := [][]string{
		{"а", "о"}, // Index fingers home position
		{"в", "л"}, // Middle fingers home position
		{"ы", "д"}, // Ring fingers home position
		{"ф", "ж"}, // Pinky fingers home position
		{"п", "р"}, // Index fingers upper row
		{"к", "о"}, // Middle fingers upper row
		{"е", "л"}, // Ring fingers upper row
		{"н", "ш"}, // Pinky fingers upper row
		{"я", "ь"}, // Index fingers lower row
		{"ч", "б"}, // Middle fingers lower row
		{"с", "ю"}, // Ring fingers lower row
		{"м", "э"}, // Pinky fingers lower row
	}

	pair := fingerPairs[g.rng.Intn(len(fingerPairs))]
	left := pair[0]
	right := pair[1]

	patterns := []string{}
	for i := 0; i < wordCount; i++ {
		pattern := g.generateFingerPairPattern(left, right)
		patterns = append(patterns, pattern)
	}

	return patterns
}

// generateEasyRussian generates common Russian words
func (g *Generator) generateEasyRussian(wordCount int) []string {
	easyWords := []string{
		"я", "ты", "он", "она", "мы", "вы", "они", "это", "то", "что",
		"как", "где", "когда", "кто", "почему", "здесь", "там", "сейчас", "тогда",
		"день", "год", "время", "жизнь", "дом", "город", "страна", "мир", "человек",
		"работа", "дело", "слово", "вопрос", "ответ", "друг", "семья", "дети", "люди",
		"большой", "маленький", "новый", "старый", "хороший", "плохой", "первый", "последний",
		"быть", "иметь", "мочь", "хотеть", "знать", "видеть", "говорить", "делать", "идти",
	}
	return g.selectRandomWords(easyWords, wordCount)
}

// generateMediumRussian generates moderate complexity Russian words
func (g *Generator) generateMediumRussian(wordCount int) []string {
	mediumWords := []string{
		"правительство", "общество", "культура", "образование", "здоровье", "экономика",
		"политика", "история", "будущее", "прошлое", "настоящее", "развитие", "система",
		"процесс", "изменение", "исследование", "проект", "программа", "университет",
		"школа", "учитель", "студент", "наука", "технология", "искусство", "спорт",
		"музыка", "литература", "философия", "религия", "закон", "право", "сообщество",
		"гражданин", "возможность", "проблема", "решение", "результат", "опыт", "знание",
	}
	return g.selectRandomWords(mediumWords, wordCount)
}

// generateHardRussian generates complex Russian words
func (g *Generator) generateHardRussian(wordCount int) []string {
	hardWords := []string{
		"интеллигенция", "индивидуализм", "универсальность", "концептуальный", "перспектива",
		"экзистенциализм", "постмодернизм", "глобализация", "капитализм", "социализм",
		"конституция", "демократия", "бюрократия", "автократия", "меритократия",
		"автономия", "гетерономия", "плюрализм", "релятивизм", "универсализм",
		"эпистемология", "методология", "идеология", "трансформация", "интеграция",
		"дифференциация", "коммуникация", "информация", "организация", "цивилизация",
		"революция", "эволюция", "модернизация", "урбанизация", "индустриализация",
	}

	words := g.selectRandomWords(hardWords, wordCount)

	// Add some punctuation for hard difficulty
	for i := 0; i < len(words); i++ {
		if i > 0 && i%10 == 0 && g.rng.Float32() < 0.5 {
			punct := []string{",", ";"}
			words[i-1] = words[i-1] + punct[g.rng.Intn(len(punct))]
		}
	}

	return words
}
