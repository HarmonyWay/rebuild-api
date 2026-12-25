// Package questionnaire defines the onboarding questionnaire, validates
// answers and stores them.
//
// Schema is the single source of truth: validation, the rules engine labels
// and GET /api/v1/questionnaire/schema all read it. To change a question or an
// option, change it here.
package questionnaire

// SchemaVersion changes when answers saved under the old schema stop being valid.
const SchemaVersion = 1

type QuestionType string

const (
	Single  QuestionType = "single"  // exactly one option
	Multi   QuestionType = "multi"   // one or more options
	Boolean QuestionType = "boolean" // yes / no
)

// None is the option that excludes every other option of a multi question.
const None = "none"

type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Condition shows a question only when another question has a given answer.
type Condition struct {
	Key    string `json:"key"`
	Equals string `json:"equals"`
}

type Question struct {
	Key     string       `json:"key"`
	Section string       `json:"section"`
	Title   string       `json:"title"`
	Hint    string       `json:"hint,omitempty"`
	Type    QuestionType `json:"type"`
	Options []Option     `json:"options,omitempty"`
	// MaxSelected limits a multi question; 0 means no limit.
	MaxSelected int        `json:"max_selected,omitempty"`
	ShowIf      *Condition `json:"show_if,omitempty"`
}

// Question keys, also the JSON field names of Answers.
const (
	KeyGender            = "gender"
	KeyAgeRange          = "age_range"
	KeyGoals             = "goals"
	KeyFaceShape         = "face_shape"
	KeyHairLength        = "hair_length"
	KeyHairTexture       = "hair_texture"
	KeyHairDensity       = "hair_density"
	KeyStylingTime       = "styling_time"
	KeySkinType          = "skin_type"
	KeySkinSensitive     = "skin_sensitive"
	KeySkinConcerns      = "skin_concerns"
	KeySkinConditions    = "skin_conditions"
	KeyPregnantOrNursing = "pregnant_or_nursing"
	KeyStyleGoal         = "style_goal"
	KeyClimate           = "climate"
	KeyBudget            = "budget"
)

// Schema lists the questions in the order the user sees them.
// The wording never rates appearance: we ask about preferences and care.
var Schema = []Question{
	{
		Key: KeyGender, Section: "about", Type: Single,
		Title: "Для кого подбираем план?",
		Options: []Option{
			{"male", "Мужчина"},
			{"female", "Женщина"},
		},
	},
	{
		Key: KeyAgeRange, Section: "about", Type: Single,
		Title: "Сколько вам лет?",
		Options: []Option{
			{"18_24", "18–24"},
			{"25_34", "25–34"},
			{"35_44", "35–44"},
			{"45_plus", "45 и старше"},
		},
	},
	{
		Key: KeyGoals, Section: "about", Type: Multi, MaxSelected: 3,
		Title: "Чего хотите добиться?",
		Hint:  "Выберите до трёх целей",
		Options: []Option{
			{"neat_look", "Выглядеть аккуратнее каждый день"},
			{"work_image", "Собрать образ для работы"},
			{"dating", "Чувствовать себя увереннее на свиданиях"},
			{"new_style", "Найти свой стиль"},
			{"self_care", "Наладить регулярный уход за собой"},
			{"confidence", "Больше уверенности в себе"},
		},
	},
	{
		Key: KeyFaceShape, Section: "hair", Type: Single,
		Title: "Какая форма лица ближе всего?",
		Hint:  "Посмотрите на иллюстрации. Если сомневаетесь, выберите «Не знаю»",
		Options: []Option{
			{"oval", "Овальное"},
			{"round", "Круглое"},
			{"square", "Квадратное"},
			{"oblong", "Вытянутое"},
			{"heart", "Сердечком"},
			{"diamond", "Ромбовидное"},
			{"not_sure", "Не знаю"},
		},
	},
	{
		Key: KeyHairLength, Section: "hair", Type: Single,
		Title: "Какая сейчас длина волос?",
		Options: []Option{
			{"buzz", "Очень короткие, под машинку"},
			{"short", "Короткие"},
			{"medium", "Средние, до плеч"},
			{"long", "Длинные, ниже плеч"},
		},
	},
	{
		Key: KeyHairTexture, Section: "hair", Type: Single,
		Title: "Какой тип волос?",
		Options: []Option{
			{"straight", "Прямые"},
			{"wavy", "Волнистые"},
			{"curly", "Кудрявые"},
			{"coily", "Мелкие тугие кудри"},
		},
	},
	{
		Key: KeyHairDensity, Section: "hair", Type: Single,
		Title: "Насколько густые волосы?",
		Options: []Option{
			{"thin", "Тонкие или редкие"},
			{"medium", "Средние"},
			{"thick", "Густые"},
		},
	},
	{
		Key: KeyStylingTime, Section: "hair", Type: Single,
		Title: "Сколько времени готовы тратить на укладку утром?",
		Options: []Option{
			{"none", "Не хочу укладывать вообще"},
			{"quick", "До 5 минут"},
			{"moderate", "5–15 минут"},
			{"any", "Сколько нужно"},
		},
	},
	{
		Key: KeySkinType, Section: "skin", Type: Single,
		Title: "Какая у вас кожа к середине дня?",
		Options: []Option{
			{"dry", "Сухая, стянутая"},
			{"oily", "Жирная, блестит везде"},
			{"combination", "Блестит только Т-зона"},
			{"normal", "Обычная, без особенностей"},
			{"not_sure", "Не знаю"},
		},
	},
	{
		Key: KeySkinSensitive, Section: "skin", Type: Boolean,
		Title: "Кожа часто краснеет, щиплет или реагирует на новые средства?",
	},
	{
		Key: KeySkinConcerns, Section: "skin", Type: Multi, MaxSelected: 3,
		Title: "Что хотелось бы улучшить?",
		Hint:  "Выберите до трёх пунктов",
		Options: []Option{
			{"acne", "Высыпания"},
			{"blackheads", "Чёрные точки"},
			{"oiliness", "Жирный блеск"},
			{"dryness", "Сухость и шелушение"},
			{"redness", "Покраснения"},
			{"dark_spots", "Пигментация и следы после высыпаний"},
			{"aging", "Первые морщины"},
			{None, "Ничего не беспокоит"},
		},
	},
	{
		Key: KeySkinConditions, Section: "skin", Type: Multi,
		Title: "Есть ли у вас что-то из этого?",
		Hint:  "С такими состояниями мы посоветуем обратиться к дерматологу и подберём только мягкий уход",
		Options: []Option{
			{"cystic_acne", "Сильные болезненные высыпания"},
			{"eczema", "Экзема или атопический дерматит"},
			{"rosacea", "Розацеа"},
			{"psoriasis", "Псориаз"},
			{None, "Ничего из этого"},
		},
	},
	{
		Key: KeyPregnantOrNursing, Section: "skin", Type: Boolean,
		Title:  "Вы беременны или кормите грудью?",
		Hint:   "Некоторые активные компоненты в это время не рекомендуются, мы их исключим",
		ShowIf: &Condition{Key: KeyGender, Equals: "female"},
	},
	{
		Key: KeyStyleGoal, Section: "style", Type: Single,
		Title: "Какой стиль вам ближе?",
		Options: []Option{
			{"casual", "Повседневный"},
			{"smart_casual", "Смарт-кэжуал"},
			{"classic", "Классический"},
			{"sporty", "Спортивный"},
			{"minimal", "Минимализм"},
			{"street", "Уличный"},
		},
	},
	{
		Key: KeyClimate, Section: "style", Type: Single,
		Title: "Какой климат там, где вы живёте?",
		Options: []Option{
			{"cold", "Холодный, долгая зима"},
			{"temperate", "Умеренный"},
			{"warm", "Тёплый"},
		},
	},
	{
		Key: KeyBudget, Section: "style", Type: Single,
		Title: "Сколько готовы тратить на уход и одежду в месяц?",
		Options: []Option{
			{"low", "До 5 000 ₽"},
			{"medium", "5 000–15 000 ₽"},
			{"high", "Больше 15 000 ₽"},
		},
	},
}

var byKey = func() map[string]Question {
	m := make(map[string]Question, len(Schema))
	for _, q := range Schema {
		m[q.Key] = q
	}
	return m
}()

// Label returns the human-readable label of an option, or the value itself
// if the option is unknown.
func Label(key, value string) string {
	for _, o := range byKey[key].Options {
		if o.Value == value {
			return o.Label
		}
	}
	return value
}

// Labels maps Label over values.
func Labels(key string, values []string) []string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = Label(key, v)
	}
	return out
}
