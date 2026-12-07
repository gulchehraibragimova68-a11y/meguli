package smart

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"smart-savdo/backend/internal/models"
)

var synonymGroups = [][]string{
	{"telefon", "smartfon", "mobil", "phone", "android", "iphone"},
	{"noutbuk", "laptop", "kompyuter", "ultrabook", "pc"},
	{"quloqchin", "naushnik", "earbuds", "airpods", "audio"},
	{"soat", "smartwatch", "aqlli soat", "watch"},
	{"changyutgich", "robot", "tozalash", "pylesos"},
	{"qahva", "kofe", "espresso", "oshxona"},
	{"ryukzak", "sumka", "bag", "xalta"},
	{"krossovka", "oyoq kiyim", "yugurish", "sport"},
	{"zaryadka", "powerbank", "batareya", "quvvat"},
}

func expandTokens(query string) []string {
	raw := strings.Fields(strings.ToLower(strings.TrimSpace(query)))
	seen := make(map[string]bool)
	var tokens []string
	for _, tok := range raw {
		tok = strings.Trim(tok, ",.!?;:\"'")
		if tok == "" {
			continue
		}
		if !seen[tok] {
			seen[tok] = true
			tokens = append(tokens, tok)
		}
		for _, grp := range synonymGroups {
			matched := false
			for _, word := range grp {
				if strings.Contains(word, tok) || strings.Contains(tok, word) {
					matched = true
					break
				}
			}
			if matched {
				for _, word := range grp {
					if !seen[word] {
						seen[word] = true
						tokens = append(tokens, word)
					}
				}
			}
		}
	}
	return tokens
}

// SearchAndScoreProducts ranks products using smart Uzbek keyword & synonym matching plus quality scores.
func SearchAndScoreProducts(products []models.Product, query, category string, maxPrice int64) []models.Product {
	tokens := expandTokens(query)
	catLower := strings.ToLower(strings.TrimSpace(category))

	var out []models.Product
	for _, p := range products {
		if catLower != "" && catLower != "barchasi" && strings.ToLower(p.Category) != catLower {
			continue
		}
		if maxPrice > 0 && p.Price > maxPrice {
			continue
		}

		score := 0
		if len(tokens) == 0 {
			score = p.QualityScore
			if p.IsRecommended {
				score += 20
			}
		} else {
			titleL := strings.ToLower(p.Title)
			descL := strings.ToLower(p.Description)
			catL := strings.ToLower(p.Category)
			tagsL := strings.ToLower(p.Tags)
			storeL := strings.ToLower(p.StoreName)

			for _, tok := range tokens {
				if strings.Contains(titleL, tok) {
					score += 40
				}
				if strings.Contains(tagsL, tok) {
					score += 25
				}
				if strings.Contains(catL, tok) {
					score += 20
				}
				if strings.Contains(descL, tok) {
					score += 12
				}
				if strings.Contains(storeL, tok) {
					score += 10
				}
			}
			if score == 0 {
				continue
			}
			if p.QualityStatus == "tasdiqlangan" {
				score += 15
			}
			score += p.QualityScore / 10
		}

		p.MatchScore = score
		out = append(out, p)
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].MatchScore != out[j].MatchScore {
			return out[i].MatchScore > out[j].MatchScore
		}
		return out[i].Rating > out[j].Rating
	})

	return out
}

var budgetRegex = regexp.MustCompile(`(\d+(?:[.,]\d+)?)\s*(mln|million|ming|k)?`)

// ExtractBudget attempts to extract a UZS budget from a natural-language query.
func ExtractBudget(query string) int64 {
	lower := strings.ToLower(query)
	matches := budgetRegex.FindAllStringSubmatch(lower, -1)
	for _, m := range matches {
		numStr := strings.ReplaceAll(m[1], ",", ".")
		val, err := strconv.ParseFloat(numStr, 64)
		if err != nil {
			continue
		}
		unit := m[2]
		switch unit {
		case "mln", "million":
			return int64(val * 1_000_000)
		case "ming", "k":
			return int64(val * 1_000)
		default:
			if val >= 50000 {
				return int64(val)
			}
		}
	}
	return 0
}

type AssistantResult struct {
	Reply           string           `json:"reply"`
	DetectedBudget  int64            `json:"detected_budget"`
	Recommendations []models.Product `json:"recommendations"`
}

// AssistantRespond generates tailored shopping advice and matching products from the catalog.
func AssistantRespond(message string, catalog []models.Product) AssistantResult {
	budget := ExtractBudget(message)
	ranked := SearchAndScoreProducts(catalog, message, "", budget)

	// If query was purely conversational (e.g. "salom" or "tavsiya ber"), fall back to top quality items within budget.
	if len(ranked) == 0 {
		ranked = SearchAndScoreProducts(catalog, "", "", budget)
	}
	if len(ranked) > 3 {
		ranked = ranked[:3]
	}

	var reply string
	switch {
	case len(ranked) == 0 && budget > 0:
		reply = fmt.Sprintf("Hozircha %s so'mgacha bo'lgan mos mahsulot topilmadi. Byudjetni biroz oshirib ko'ring yoki boshqa kategoriya tanlang.", formatUZS(budget))
	case len(ranked) > 0 && budget > 0:
		reply = fmt.Sprintf("Sizning %s so'm byudjetingiz va so'rovingizga mos %d ta sifat nazoratidan o'tgan mahsulotni saraladim:", formatUZS(budget), len(ranked))
	case len(ranked) > 0:
		reply = fmt.Sprintf("So'rovingiz bo'yicha eng yuqori sifat va reytingga ega %d ta tavsiya tayyor:", len(ranked))
	default:
		reply = "Qaysi turdagi mahsulot qidirayotganingizni yozing (masalan: '5 mln gacha smartfon' yoki 'sport uchun soat')."
	}

	return AssistantResult{
		Reply:           reply,
		DetectedBudget:  budget,
		Recommendations: ranked,
	}
}

func formatUZS(n int64) string {
	s := strconv.FormatInt(n, 10)
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	parts = append([]string{s}, parts...)
	return strings.Join(parts, " ")
}

// EvaluateProductFraud checks suspicious product listings before publishing.
func EvaluateProductFraud(p models.Product) (flagged bool, severity, reason string) {
	if p.Price <= 1000 {
		return true, "yuqori", "Mahsulot narxi g'ayritabiiy darajada past (ehtimoliy firibgarlik yoki xato)."
	}
	if p.Price > 200_000_000 {
		return true, "orta", "Juda yuqori narx ko'rsatilgan — Nazoratchi tekshiruvi talab etiladi."
	}
	if p.QualityScore < 60 {
		return true, "orta", "Sifat ko'rsatkichi minimal me'yordan past."
	}
	return false, "", ""
}

// EvaluateOrderFraud inspects order amount and volume anomalies.
func EvaluateOrderFraud(totalAmount int64, itemCount int) (flagged bool, severity, reason string) {
	if totalAmount >= 30_000_000 {
		return true, "yuqori", "Katta summadagi buyurtma (30 mln+ UZS) — qo'shimcha xavfsizlik tekshiruvi."
	}
	if itemCount >= 15 {
		return true, "orta", "Bir buyurtmada juda ko'p mahsulot — ulgurji/shubhali faoliyat tekshiruvi."
	}
	return false, "", ""
}

type Diagnosis struct {
	Category     string
	AutoSolution string
	AssignedRole string
	NeedsHuman   bool
}

// DiagnoseIssue classifies a user's problem and proposes an immediate smart resolution.
func DiagnoseIssue(issue string) Diagnosis {
	l := strings.ToLower(issue)
	switch {
	case strings.Contains(l, "kafolat") || strings.Contains(l, "garantiya") || strings.Contains(l, "buzil"):
		return Diagnosis{
			Category:     "kafolat",
			AutoSolution: "Buyurtmalar -> Aqlli kafolat bo'limidan raqamli kafolat talonini tanlang va 'Kafolat murojaati' tugmasini bosing. Seriya kodingiz avtomatik tasdiqlanadi.",
			AssignedRole: models.RoleInspector,
			NeedsHuman:   true,
		}
	case strings.Contains(l, "yetkaz") || strings.Contains(l, "kechik") || strings.Contains(l, "kuryer"):
		return Diagnosis{
			Category:     "yetkazib_berish",
			AutoSolution: "Buyurtmalar bo'limida buyurtmangiz holatini ('Qabul qilindi' -> 'Yo'lda' -> 'Yetkazildi') kuzatishingiz mumkin. Kechikish 2 soatdan oshsa, texnik yordam kuryer bilan bog'lanadi.",
			AssignedRole: models.RoleSupport,
			NeedsHuman:   true,
		}
	case strings.Contains(l, "firib") || strings.Contains(l, "soxta") || strings.Contains(l, "sifat") || strings.Contains(l, "shikoyat"):
		return Diagnosis{
			Category:     "sifat_va_xavfsizlik",
			AutoSolution: "Shikoyatingiz Nazoratchi va Firibgarlikdan himoya tizimiga yuborildi. Tekshiruv yakunigacha to'lov himoyalangan holatda saqlanadi.",
			AssignedRole: models.RoleInspector,
			NeedsHuman:   true,
		}
	case strings.Contains(l, "tolov") || strings.Contains(l, "to'lov") || strings.Contains(l, "pul") || strings.Contains(l, "karta"):
		return Diagnosis{
			Category:     "tolov",
			AutoSolution: "Agar kartadan mablag' yechilib, buyurtma ko'rinmasa, 10 daqiqa ichida avtomatik qaytarish ishga tushadi. Muammo saqlansa texnik yordam xodimi tekshiradi.",
			AssignedRole: models.RoleSupport,
			NeedsHuman:   true,
		}
	default:
		return Diagnosis{
			Category:     "umumiy",
			AutoSolution: "Platformadan foydalanish bo'yicha: Bosh sahifadagi qidiruv, ovozli yordamchi yoki Pastki menyudagi Profil -> Rollar bo'limidan foydalanishingiz mumkin. Qo'shimcha yordam uchun operatorga yuborildi.",
			AssignedRole: models.RoleSupport,
			NeedsHuman:   false,
		}
	}
}
