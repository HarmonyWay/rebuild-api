package plans

// This file holds the content of the rules engine: which haircuts, actives,
// capsule items and habits fit which answers. It is a first draft based on
// common grooming advice; edit the tables freely, the logic lives in rules.go.
// Keys are option values from internal/questionnaire/schema.go.

// --- Haircut ---------------------------------------------------------------

// haircutDirections maps gender → face shape → 2-3 haircut directions.
var haircutDirections = map[string]map[string][]string{
	"male": {
		"oval":     {"текстурный кроп", "андеркат с зачёсом назад", "классический полубокс"},
		"round":    {"квифф с короткими висками", "фейд с объёмным текстурным верхом", "помпадур с коротким тейпером"},
		"square":   {"текстурный кроп с мягкими висками", "классическая стрижка на пробор", "кэжуал-стрижка средней длины"},
		"oblong":   {"французский кроп с чёлкой вперёд", "айви лиг", "стрижка средней длины с объёмом по бокам"},
		"heart":    {"стрижка средней длины с текстурой", "стрижка на пробор с удлинённым верхом", "лёгкая чёлка набок"},
		"diamond":  {"текстурная чёлка вперёд", "средняя длина с зачёсом назад", "кроп с мягкими висками"},
		"not_sure": {"текстурный кроп", "классическая стрижка на пробор"},
	},
	"female": {
		"oval":     {"удлинённое каре", "многослойная стрижка средней длины", "пикси с удлинённой чёлкой"},
		"round":    {"удлинённое асимметричное каре", "многослойная стрижка ниже плеч с прядями у лица", "стрижка с удлинённой косой чёлкой"},
		"square":   {"мягкие слои с прядями у лица", "удлинённое каре с лёгкой волной", "шег средней длины"},
		"oblong":   {"каре до подбородка с объёмом по бокам", "стрижка с чёлкой-шторкой", "волнистые слои средней длины"},
		"heart":    {"каре чуть ниже подбородка", "чёлка-шторка", "слои от уровня подбородка"},
		"diamond":  {"чёлка-шторка с мягкими слоями", "удлинённое каре", "шег"},
		"not_sure": {"многослойная стрижка средней длины", "удлинённое каре"},
	},
}

// textureDirections replaces the first direction for hair that needs its own cut.
var textureDirections = map[string]map[string]string{
	"male": {
		"curly": "кудрявый верх длиной 4–6 см с тейпером на висках",
		"coily": "тейпер-фейд с естественной текстурой сверху",
	},
	"female": {
		"curly": "стрижка для кудрявых волос по сухим волосам со слоями",
		"coily": "стрижка по форме кудрей с объёмом у корней",
	},
}

var densityNotes = map[string]string{
	"thin":  "Волосы тонкие: не филировать сильно, добавить текстуру для визуального объёма.",
	"thick": "Волосы густые: убрать лишний объём филировкой, особенно на висках и затылке.",
}

var textureNotes = map[string]string{
	"wavy":  "Волосы волнистые: стричь с учётом волны, не выпрямлять при стрижке.",
	"curly": "Волосы кудрявые: оставить длину, чтобы кудри легли; стричь по сухим волосам.",
	"coily": "Тугие кудри: стричь по естественной форме, не утягивать и не филировать.",
}

var stylingNotes = map[string]string{
	"none":     "Укладывать не готов(а): форма должна держаться сама, без средств и фена.",
	"quick":    "На укладку до 5 минут: максимум одно средство и пальцы вместо фена.",
	"moderate": "На укладку 5–15 минут: можно фен и одно-два средства.",
}

var lengthNotes = map[string]string{
	"long": "Сейчас длинные волосы: предложить вариант без радикального укорачивания.",
	"buzz": "Сейчас волосы под машинку: учесть, что нужную длину придётся отращивать.",
}

// --- Skincare --------------------------------------------------------------

// active is one ingredient family the plan may recommend.
type active struct {
	// Name is shown to the LLM in allowed_actives.
	Name string
	// Family groups actives that the safety rules allow or block together.
	Family string
}

// Ingredient families.
const (
	famRetinoid   = "retinoid"
	famBHA        = "bha"
	famAHA        = "aha"
	famVitaminC   = "vitamin_c"
	famAzelaic    = "azelaic"
	famNiacinamid = "niacinamide"
	famHydrating  = "hydrating"
	famSoothing   = "soothing"
)

// concernActives lists actives per concern, best first.
var concernActives = map[string][]active{
	"acne":       {{"салициловая кислота 2%", famBHA}, {"азелаиновая кислота 10%", famAzelaic}, {"ниацинамид 5%", famNiacinamid}},
	"blackheads": {{"салициловая кислота 2%", famBHA}, {"ниацинамид 5%", famNiacinamid}},
	"oiliness":   {{"ниацинамид 5%", famNiacinamid}, {"салициловая кислота 2%", famBHA}},
	"dryness":    {{"гиалуроновая кислота", famHydrating}, {"мочевина 5%", famHydrating}},
	"redness":    {{"азелаиновая кислота 10%", famAzelaic}, {"пантенол", famSoothing}},
	"dark_spots": {{"азелаиновая кислота 10%", famAzelaic}, {"витамин C 10%", famVitaminC}},
	"aging":      {{"ретинол 0,2%", famRetinoid}, {"ниацинамид 5%", famNiacinamid}},
}

// skinTypeActives is used when no concern was chosen.
var skinTypeActives = map[string][]active{
	"dry":         {{"гиалуроновая кислота", famHydrating}},
	"oily":        {{"ниацинамид 5%", famNiacinamid}},
	"combination": {{"ниацинамид 5%", famNiacinamid}},
}

// gentleActives replace anything the safety rules removed.
var gentleActives = []active{{"пантенол", famSoothing}, {"гиалуроновая кислота", famHydrating}}

// maxActives keeps routines beginner-friendly.
const maxActives = 2

// familyNames are the words the LLM must not use when a family is blocked.
// The validator matches whole words with Russian case endings, so list each
// ingredient once in the nominative case, plus English names.
var familyNames = map[string][]string{
	famRetinoid: {"ретинол", "ретиналь", "ретиноиды", "третиноин", "адапален", "изотретиноин", "retinol", "retinoid", "tretinoin", "adapalene"},
	famBHA:      {"салициловая кислота", "BHA", "salicylic"},
	famAHA:      {"гликолевая кислота", "молочная кислота", "миндальная кислота", "AHA", "glycolic"},
	famVitaminC: {"аскорбиновая кислота", "витамин C", "витамин С"}, // Latin and Cyrillic C
	famAzelaic:  {"азелаиновая кислота", "azelaic"},
}

// AHAs are never in concernActives, but stay blocked wherever acids are,
// so the LLM cannot bring them in on its own.
var (
	// Pregnancy and breastfeeding: retinoids and salicylic acid are not recommended.
	pregnancyBlocked = []string{famRetinoid, famBHA}
	// Sensitive skin: no exfoliating acids, retinoids or strong vitamin C.
	sensitiveBlocked = []string{famRetinoid, famBHA, famAHA, famVitaminC}
	// Medical conditions are for a dermatologist: only gentle care.
	conditionBlocked = []string{famRetinoid, famBHA, famAHA, famVitaminC, famAzelaic}
)

// --- Wardrobe --------------------------------------------------------------

// capsuleItems maps gender → style → 6 core items; climate adds the 7th.
var capsuleItems = map[string]map[string][]string{
	"male": {
		"casual":       {"белая футболка", "серый лонгслив", "тёмные прямые джинсы", "бежевые чиносы", "однотонный свитшот", "белые кожаные кеды"},
		"smart_casual": {"белая оксфорд-рубашка", "тёмно-синий джемпер", "бежевые чиносы", "тёмные джинсы без потёртостей", "неструктурированный пиджак", "замшевые челси или лоферы"},
		"classic":      {"белая рубашка", "голубая рубашка", "тёмно-синий костюм", "серые шерстяные брюки", "тонкий джемпер", "кожаные оксфорды"},
		"sporty":       {"однотонные футболки", "джоггеры", "свитшот", "лёгкая ветровка", "беговые кроссовки", "спортивные шорты"},
		"minimal":      {"белая футболка", "чёрная футболка", "прямые чёрные брюки", "тёмные джинсы", "шерстяной джемпер", "белые минималистичные кеды"},
		"street":       {"оверсайз-худи", "широкие карго-брюки", "футболка с принтом", "бомбер", "массивные кроссовки", "кепка"},
	},
	"female": {
		"casual":       {"белая футболка", "прямые джинсы", "кардиган", "лонгслив в полоску", "белые кеды", "сумка-тоут"},
		"smart_casual": {"сатиновая блуза", "прямые брюки", "жакет", "джемпер тонкой вязки", "лоферы", "юбка миди"},
		"classic":      {"белая рубашка", "брюки со стрелками", "жакет", "платье-футляр", "лодочки на устойчивом каблуке", "тренч"},
		"sporty":       {"легинсы", "базовый топ", "худи", "ветровка", "кроссовки", "костюм из футера"},
		"minimal":      {"белая футболка", "чёрные прямые брюки", "свитер нейтрального цвета", "платье-комбинация", "минималистичные кеды", "сумка простой формы"},
		"street":       {"оверсайз-худи", "широкие джинсы", "кроп-топ", "бомбер", "массивные кроссовки", "сумка через плечо"},
	},
}

var climateItems = map[string]string{
	"cold":      "тёплое шерстяное пальто или пуховик",
	"temperate": "лёгкая куртка или тренч",
	"warm":      "льняная рубашка",
}

var stylePalettes = map[string][]string{
	"casual":       {"белый", "серый", "тёмно-синий", "бежевый"},
	"smart_casual": {"тёмно-синий", "белый", "серый", "коричневый", "оливковый"},
	"classic":      {"тёмно-синий", "серый", "белый", "бордовый"},
	"sporty":       {"чёрный", "серый", "белый", "один яркий акцент"},
	"minimal":      {"чёрный", "белый", "серый", "бежевый"},
	"street":       {"чёрный", "хаки", "белый", "один яркий акцент"},
}

// budgetRUB is a monthly amount for each budget option, as the prompt expects a number.
var budgetRUB = map[string]int{"low": 5000, "medium": 15000, "high": 30000}

// --- Habits ----------------------------------------------------------------

// Habit keys are stable: check-ins store them.
const (
	HabitSkincareAM  = "skincare_am"
	HabitSkincarePM  = "skincare_pm"
	HabitSPF         = "spf"
	HabitHairStyling = "hair_styling"
	HabitOutfitPrep  = "outfit_prep"
	HabitWater       = "water"
	HabitSleep       = "sleep"
)

// maxHabitKeys matches the LLM schema: it picks 3-5 habits from these keys.
const maxHabitKeys = 5
