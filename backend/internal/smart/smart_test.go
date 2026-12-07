package smart

import (
	"testing"

	"smart-savdo/backend/internal/models"
)

func TestSearchAndScoreProductsWithSynonyms(t *testing.T) {
	catalog := []models.Product{
		{ID: 1, Title: "Smartfon Nova X12", Category: "Elektronika", Tags: "smartfon android", Price: 4000000, QualityStatus: "tasdiqlangan", QualityScore: 95, Rating: 4.9},
		{ID: 2, Title: "Qahva Tayyorlagich", Category: "Uy texnikasi", Tags: "qahva oshxona", Price: 1200000, QualityStatus: "tasdiqlangan", QualityScore: 88, Rating: 4.6},
	}

	// "telefon" should match "Smartfon" via Uzbek synonym expansion.
	res := SearchAndScoreProducts(catalog, "telefon", "", 0)
	if len(res) != 1 || res[0].ID != 1 {
		t.Fatalf("kutilgan natija ID=1, olindi: %+v", res)
	}
}

func TestAssistantRespondWithBudget(t *testing.T) {
	catalog := []models.Product{
		{ID: 1, Title: "Smartfon Nova X12", Category: "Elektronika", Tags: "telefon", Price: 4250000, QualityStatus: "tasdiqlangan", QualityScore: 95},
		{ID: 2, Title: "Ultrabook AirPro", Category: "Elektronika", Tags: "noutbuk", Price: 8900000, QualityStatus: "tasdiqlangan", QualityScore: 94},
	}

	res := AssistantRespond("5 mln gacha telefon tavsiya qil", catalog)
	if res.DetectedBudget != 5000000 {
		t.Fatalf("byudjet 5000000 kutilgan edi, olindi: %d", res.DetectedBudget)
	}
	if len(res.Recommendations) != 1 || res.Recommendations[0].ID != 1 {
		t.Fatalf("tavsiya ichida faqat 5 mln gacha bo'lgan telefon bo'lishi kerak, olindi: %+v", res.Recommendations)
	}
}

func TestDiagnoseIssue(t *testing.T) {
	d := DiagnoseIssue("Kafolat muddati bo'yicha murojaat qilmoqchiman")
	if d.Category != "kafolat" || !d.NeedsHuman {
		t.Fatalf("kutilmagan tashxis: %+v", d)
	}
}
