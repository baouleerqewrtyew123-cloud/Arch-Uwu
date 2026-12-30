//go:build linux

package tui

// mascotMood selects the cat mascot's face, art and phrases. The mascot is
// shown on every screen (footer face + phrase), in dialogs and while work is
// running: happy when an apply succeeds, crying when something fails.
type mascotMood int

const (
	moodIdle mascotMood = iota
	moodHappy
	moodCry
	moodWork
	moodCurious
)

var mascotArtTable = map[mascotMood][]string{
	moodIdle: {
		"   /\\_/\\   ",
		"  ( ^.^ )  ",
		"   > ^ <   ",
	},
	moodHappy: {
		"   /\\_/\\   ",
		"  ( ^▽^ )/ ",
		"   > ♡ <   ",
	},
	moodCry: {
		"   /\\_/\\   ",
		"  ( T_T )~ ",
		"   > ︿ <   ",
	},
	moodWork: {
		"   /\\_/\\   ",
		"  ( o.o )  ",
		"   > ^ <   ",
	},
	moodCurious: {
		"   /\\_/\\   ",
		"  ( •ᴗ• )? ",
		"   > ^ <   ",
	},
}

var mascotFaceTable = map[mascotMood]string{
	moodIdle:    "(=^.^=)",
	moodHappy:   "(=^▽^=)",
	moodCry:     "(=T_T=)",
	moodWork:    "(=o.o=)",
	moodCurious: "(=?•?=)",
}

// mascotQuotes are the long meme lines shown in dialogs, on the home screen
// and in the working/result boxes.
var mascotQuotes = map[mascotMood][]string{
	moodIdle: {
		"уву, Arch сам себя не офеминит!",
		"ня~ конфиги сами себя не покрасят",
		"мяу! котик следит за твоими dotfiles",
		"uwu mode: enabled, хвостик распушён",
		"котик на посту: всё под контролем",
	},
	moodHappy: {
		"мяу! всё получилось, ты молодец!",
		"ура-ура! конфиги покрашены, котик мурчит~",
		"ня~ идеально, даже хвостик дрожит от радости!",
		"Femboyness растёт, котик танцует!",
		"котик радуется и ставит лапку вверх!",
	},
	moodCry: {
		"няяя... что-то сломалось, котик плачет :(",
		"ой-ой, ошибка... но бэкап спасёт!",
		"*шмыг* котик вернул всё как было, не переживай",
		"уву... конфиг не приняли, зато откат сработал",
		"котик пустил слезу, но файлы целы",
	},
	moodWork: {
		"котик печатает лапками... подожди чуток",
		"мяу! крашу конфиги, не трогай терминал",
		"работаем-работаем, уву~",
		"котик старается, ещё немного!",
	},
	moodCurious: {
		"котик спрашивает: точно применяем?",
		"мяу? проверим список файлов?",
		"котик навострил уши: ждём твоего решения",
		"уву? нажми да или нет, котик подождёт",
	},
}

// mascotShortQuotes fit into a one-line footer next to the key hints.
var mascotShortQuotes = map[mascotMood][]string{
	moodIdle:    {"уву~", "мяу!", "котик одобряет", "ня~ всё ок"},
	moodHappy:   {"ура!", "мурр~", "котик счастлив", "ня~!"},
	moodCry:     {"плак-плак", "ой-ой...", "котик плачет", "няяя..."},
	moodWork:    {"работаю...", "лапки шуршат", "мяу! хрум-хрум", "ещё чуть-чуть"},
	moodCurious: {"мяу?", "точно?", "котик ждёт", "уву?"},
}

func (a *App) moodColor() RGB {
	switch a.mood {
	case moodCry:
		return mocha.Red
	case moodHappy:
		return mocha.Green
	case moodCurious:
		return mocha.Yellow
	case moodWork:
		return a.preset.Accent
	default:
		return a.preset.Accent
	}
}

func (a *App) mascotFace() string {
	if f, ok := mascotFaceTable[a.mood]; ok {
		return f
	}
	return mascotFaceTable[moodIdle]
}

func (a *App) mascotArt() []string {
	if art, ok := mascotArtTable[a.mood]; ok {
		return art
	}
	return mascotArtTable[moodIdle]
}

func pickMascot(list map[mascotMood][]string, mood mascotMood, frame int) string {
	qs := list[mood]
	if len(qs) == 0 {
		qs = list[moodIdle]
	}
	if len(qs) == 0 {
		return ""
	}
	i := (frame / 55) % len(qs)
	if i < 0 {
		i += len(qs)
	}
	return qs[i]
}

func (a *App) mascotQuote() string { return pickMascot(mascotQuotes, a.mood, a.frame) }
func (a *App) mascotShort() string { return pickMascot(mascotShortQuotes, a.mood, a.frame) }

// mascotArtLines returns the cat drawing plus a meme phrase, centered to the
// width used inside boxes and dialogs.
func (a *App) mascotArtLines(w int) []string {
	if w <= 0 {
		w = 60
	}
	col := a.moodColor()
	var out []string
	for _, l := range a.mascotArt() {
		out = append(out, center(paint(col, l), w))
	}
	out = append(out, center(paint(a.preset.Accent, "« "+a.mascotQuote()+" »"), w))
	return out
}

// mascotFooter is the one-line footer every screen uses: the cat face, a
// short meme phrase and the key hints, all centered into w cells.
func (a *App) mascotFooter(hint string, w int) string {
	face := paintB(a.moodColor(), a.mascotFace())
	short := paint(a.moodColor(), a.mascotShort())
	sep := paint(mocha.Overlay1, " · ")
	fixed := visibleWidth(face) + visibleWidth(short) + visibleWidth(sep) + 1
	avail := w - fixed
	if avail < 8 {
		avail = 8
	}
	hint = truncate(hint, avail)
	return center(face+" "+short+sep+paint(mocha.Overlay1, hint), w)
}
