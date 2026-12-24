package spinner

// SpinnerDefinition describes a single spinner animation in [SPINNERS].
//
//nolint:revive // Exported name is part of the public API.
type SpinnerDefinition struct {
	// Interval is the time in milliseconds between frames.
	Interval float64
	// Frames is the sequence of animation frames.
	Frames []string
}

// materialSpinnerAdvanceFrame is another frame repeated in the material spinner.
const materialSpinnerAdvanceFrame = "█████████▁▁▁▁▁▁▁▁▁▁▁"

// materialSpinnerFrame is the frame repeated in the material spinner.
const materialSpinnerFrame = "▁██████████████▁▁▁▁▁"

// SPINNERS is the full table of spinner definitions from rich._spinners.
var SPINNERS = map[string]SpinnerDefinition{
	"dots": {
		Interval: 80,
		Frames: []string{
			"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧",
			"⠇", "⠏",
		},
	},
	"dots2": {
		Interval: 80,
		Frames: []string{
			"⣾", "⣽", "⣻", "⢿", "⡿", "⣟", "⣯", "⣷",
		},
	},
	"dots3": {
		Interval: 80,
		Frames: []string{
			"⠋", "⠙", "⠚", "⠞", "⠖", "⠦", "⠴", "⠲",
			"⠳", "⠓",
		},
	},
	"dots4": {
		Interval: 80,
		Frames: []string{
			"⠄", "⠆", "⠇", "⠋", "⠙", "⠸", "⠰", "⠠",
			"⠰", "⠸", "⠙", "⠋", "⠇", "⠆",
		},
	},
	"dots5": {
		Interval: 80,
		Frames: []string{
			"⠋", "⠙", "⠚", "⠒", "⠂", "⠂", "⠒", "⠲",
			"⠴", "⠦", "⠖", "⠒", "⠐", "⠐", "⠒", "⠓",
			"⠋",
		},
	},
	"dots6": {
		Interval: 80,
		Frames: []string{
			"⠁", "⠉", "⠙", "⠚", "⠒", "⠂", "⠂", "⠒",
			"⠲", "⠴", "⠤", "⠄", "⠄", "⠤", "⠴", "⠲",
			"⠒", "⠂", "⠂", "⠒", "⠚", "⠙", "⠉", "⠁",
		},
	},
	"dots7": {
		Interval: 80,
		Frames: []string{
			"⠈", "⠉", "⠋", "⠓", "⠒", "⠐", "⠐", "⠒",
			"⠖", "⠦", "⠤", "⠠", "⠠", "⠤", "⠦", "⠖",
			"⠒", "⠐", "⠐", "⠒", "⠓", "⠋", "⠉", "⠈",
		},
	},
	"dots8": {
		Interval: 80,
		Frames: []string{
			"⠁", "⠁", "⠉", "⠙", "⠚", "⠒", "⠂", "⠂",
			"⠒", "⠲", "⠴", "⠤", "⠄", "⠄", "⠤", "⠠",
			"⠠", "⠤", "⠦", "⠖", "⠒", "⠐", "⠐", "⠒",
			"⠓", "⠋", "⠉", "⠈", "⠈",
		},
	},
	"dots9": {
		Interval: 80,
		Frames: []string{
			"⢹", "⢺", "⢼", "⣸", "⣇", "⡧", "⡗", "⡏",
		},
	},
	"dots10": {
		Interval: 80,
		Frames: []string{
			"⢄", "⢂", "⢁", "⡁", "⡈", "⡐", "⡠",
		},
	},
	"dots11": {
		Interval: 100,
		Frames: []string{
			"⠁", "⠂", "⠄", "⡀", "⢀", "⠠", "⠐", "⠈",
		},
	},
	"dots12": {
		Interval: 80,
		Frames: []string{
			"⢀⠀", "⡀⠀", "⠄⠀", "⢂⠀", "⡂⠀", "⠅⠀", "⢃⠀", "⡃⠀",
			"⠍⠀", "⢋⠀", "⡋⠀", "⠍⠁", "⢋⠁", "⡋⠁", "⠍⠉", "⠋⠉",
			"⠋⠉", "⠉⠙", "⠉⠙", "⠉⠩", "⠈⢙", "⠈⡙", "⢈⠩", "⡀⢙",
			"⠄⡙", "⢂⠩", "⡂⢘", "⠅⡘", "⢃⠨", "⡃⢐", "⠍⡐", "⢋⠠",
			"⡋⢀", "⠍⡁", "⢋⠁", "⡋⠁", "⠍⠉", "⠋⠉", "⠋⠉", "⠉⠙",
			"⠉⠙", "⠉⠩", "⠈⢙", "⠈⡙", "⠈⠩", "⠀⢙", "⠀⡙", "⠀⠩",
			"⠀⢘", "⠀⡘", "⠀⠨", "⠀⢐", "⠀⡐", "⠀⠠", "⠀⢀", "⠀⡀",
		},
	},
	"dots8Bit": {
		Interval: 80,
		Frames: []string{
			"⠀", "⠁", "⠂", "⠃", "⠄", "⠅", "⠆", "⠇",
			"⡀", "⡁", "⡂", "⡃", "⡄", "⡅", "⡆", "⡇",
			"⠈", "⠉", "⠊", "⠋", "⠌", "⠍", "⠎", "⠏",
			"⡈", "⡉", "⡊", "⡋", "⡌", "⡍", "⡎", "⡏",
			"⠐", "⠑", "⠒", "⠓", "⠔", "⠕", "⠖", "⠗",
			"⡐", "⡑", "⡒", "⡓", "⡔", "⡕", "⡖", "⡗",
			"⠘", "⠙", "⠚", "⠛", "⠜", "⠝", "⠞", "⠟",
			"⡘", "⡙", "⡚", "⡛", "⡜", "⡝", "⡞", "⡟",
			"⠠", "⠡", "⠢", "⠣", "⠤", "⠥", "⠦", "⠧",
			"⡠", "⡡", "⡢", "⡣", "⡤", "⡥", "⡦", "⡧",
			"⠨", "⠩", "⠪", "⠫", "⠬", "⠭", "⠮", "⠯",
			"⡨", "⡩", "⡪", "⡫", "⡬", "⡭", "⡮", "⡯",
			"⠰", "⠱", "⠲", "⠳", "⠴", "⠵", "⠶", "⠷",
			"⡰", "⡱", "⡲", "⡳", "⡴", "⡵", "⡶", "⡷",
			"⠸", "⠹", "⠺", "⠻", "⠼", "⠽", "⠾", "⠿",
			"⡸", "⡹", "⡺", "⡻", "⡼", "⡽", "⡾", "⡿",
			"⢀", "⢁", "⢂", "⢃", "⢄", "⢅", "⢆", "⢇",
			"⣀", "⣁", "⣂", "⣃", "⣄", "⣅", "⣆", "⣇",
			"⢈", "⢉", "⢊", "⢋", "⢌", "⢍", "⢎", "⢏",
			"⣈", "⣉", "⣊", "⣋", "⣌", "⣍", "⣎", "⣏",
			"⢐", "⢑", "⢒", "⢓", "⢔", "⢕", "⢖", "⢗",
			"⣐", "⣑", "⣒", "⣓", "⣔", "⣕", "⣖", "⣗",
			"⢘", "⢙", "⢚", "⢛", "⢜", "⢝", "⢞", "⢟",
			"⣘", "⣙", "⣚", "⣛", "⣜", "⣝", "⣞", "⣟",
			"⢠", "⢡", "⢢", "⢣", "⢤", "⢥", "⢦", "⢧",
			"⣠", "⣡", "⣢", "⣣", "⣤", "⣥", "⣦", "⣧",
			"⢨", "⢩", "⢪", "⢫", "⢬", "⢭", "⢮", "⢯",
			"⣨", "⣩", "⣪", "⣫", "⣬", "⣭", "⣮", "⣯",
			"⢰", "⢱", "⢲", "⢳", "⢴", "⢵", "⢶", "⢷",
			"⣰", "⣱", "⣲", "⣳", "⣴", "⣵", "⣶", "⣷",
			"⢸", "⢹", "⢺", "⢻", "⢼", "⢽", "⢾", "⢿",
			"⣸", "⣹", "⣺", "⣻", "⣼", "⣽", "⣾", "⣿",
		},
	},
	"line": {
		Interval: 130,
		Frames: []string{
			"-", "\\", "|", "/",
		},
	},
	"line2": {
		Interval: 100,
		Frames: []string{
			"⠂", "-", "–", "—", "–", "-",
		},
	},
	"pipe": {
		Interval: 100,
		Frames: []string{
			"┤", "┘", "┴", "└", "├", "┌", "┬", "┐",
		},
	},
	"simpleDots": {
		Interval: 400,
		Frames: []string{
			".  ", ".. ", "...", "   ",
		},
	},
	"simpleDotsScrolling": {
		Interval: 200,
		Frames: []string{
			".  ", ".. ", "...", " ..", "  .", "   ",
		},
	},
	"star": {
		Interval: 70,
		Frames: []string{
			"✶", "✸", "✹", "✺", "✹", "✷",
		},
	},
	"star2": {
		Interval: 80,
		Frames: []string{
			"+", "x", "*",
		},
	},
	"flip": {
		Interval: 70,
		Frames: []string{
			"_", "_", "_", "-", "`", "`", "'", "´",
			"-", "_", "_", "_",
		},
	},
	"hamburger": {
		Interval: 100,
		Frames: []string{
			"☱", "☲", "☴",
		},
	},
	"growVertical": {
		Interval: 120,
		Frames: []string{
			"▁", "▃", "▄", "▅", "▆", "▇", "▆", "▅",
			"▄", "▃",
		},
	},
	"growHorizontal": {
		Interval: 120,
		Frames: []string{
			"▏", "▎", "▍", "▌", "▋", "▊", "▉", "▊",
			"▋", "▌", "▍", "▎",
		},
	},
	"balloon": {
		Interval: 140,
		Frames: []string{
			" ", ".", "o", "O", "@", "*", " ",
		},
	},
	"balloon2": {
		Interval: 120,
		Frames: []string{
			".", "o", "O", "°", "O", "o", ".",
		},
	},
	"noise": {
		Interval: 100,
		Frames: []string{
			"▓", "▒", "░",
		},
	},
	"bounce": {
		Interval: 120,
		Frames: []string{
			"⠁", "⠂", "⠄", "⠂",
		},
	},
	"boxBounce": {
		Interval: 120,
		Frames: []string{
			"▖", "▘", "▝", "▗",
		},
	},
	"boxBounce2": {
		Interval: 100,
		Frames: []string{
			"▌", "▀", "▐", "▄",
		},
	},
	"triangle": {
		Interval: 50,
		Frames: []string{
			"◢", "◣", "◤", "◥",
		},
	},
	"arc": {
		Interval: 100,
		Frames: []string{
			"◜", "◠", "◝", "◞", "◡", "◟",
		},
	},
	"circle": {
		Interval: 120,
		Frames: []string{
			"◡", "⊙", "◠",
		},
	},
	"squareCorners": {
		Interval: 180,
		Frames: []string{
			"◰", "◳", "◲", "◱",
		},
	},
	"circleQuarters": {
		Interval: 120,
		Frames: []string{
			"◴", "◷", "◶", "◵",
		},
	},
	"circleHalves": {
		Interval: 50,
		Frames: []string{
			"◐", "◓", "◑", "◒",
		},
	},
	"squish": {
		Interval: 100,
		Frames: []string{
			"╫", "╪",
		},
	},
	"toggle": {
		Interval: 250,
		Frames: []string{
			"⊶", "⊷",
		},
	},
	"toggle2": {
		Interval: 80,
		Frames: []string{
			"▫", "▪",
		},
	},
	"toggle3": {
		Interval: 120,
		Frames: []string{
			"□", "■",
		},
	},
	"toggle4": {
		Interval: 100,
		Frames: []string{
			"■", "□", "▪", "▫",
		},
	},
	"toggle5": {
		Interval: 100,
		Frames: []string{
			"▮", "▯",
		},
	},
	"toggle6": {
		Interval: 300,
		Frames: []string{
			"ဝ", "၀",
		},
	},
	"toggle7": {
		Interval: 80,
		Frames: []string{
			"⦾", "⦿",
		},
	},
	"toggle8": {
		Interval: 100,
		Frames: []string{
			"◍", "◌",
		},
	},
	"toggle9": {
		Interval: 100,
		Frames: []string{
			"◉", "◎",
		},
	},
	"toggle10": {
		Interval: 100,
		Frames: []string{
			"㊂", "㊀", "㊁",
		},
	},
	"toggle11": {
		Interval: 50,
		Frames: []string{
			"⧇", "⧆",
		},
	},
	"toggle12": {
		Interval: 120,
		Frames: []string{
			"☗", "☖",
		},
	},
	"toggle13": {
		Interval: 80,
		Frames: []string{
			"=", "*", "-",
		},
	},
	"arrow": {
		Interval: 100,
		Frames: []string{
			"←", "↖", "↑", "↗", "→", "↘", "↓", "↙",
		},
	},
	"arrow2": {
		Interval: 80,
		Frames: []string{
			"⬆️ ", "↗️ ", "➡️ ", "↘️ ", "⬇️ ", "↙️ ", "⬅️ ", "↖️ ",
		},
	},
	"arrow3": {
		Interval: 120,
		Frames: []string{
			"▹▹▹▹▹", "▸▹▹▹▹", "▹▸▹▹▹", "▹▹▸▹▹", "▹▹▹▸▹", "▹▹▹▹▸",
		},
	},
	"bouncingBar": {
		Interval: 80,
		Frames: []string{
			"[    ]", "[=   ]", "[==  ]", "[=== ]", "[ ===]", "[  ==]", "[   =]", "[    ]",
			"[   =]", "[  ==]", "[ ===]", "[====]", "[=== ]", "[==  ]", "[=   ]",
		},
	},
	"bouncingBall": {
		Interval: 80,
		Frames: []string{
			"( ●    )", "(  ●   )", "(   ●  )", "(    ● )", "(     ●)", "(    ● )", "(   ●  )", "(  ●   )",
			"( ●    )", "(●     )",
		},
	},
	"smiley": {
		Interval: 200,
		Frames: []string{
			"😄 ", "😝 ",
		},
	},
	"monkey": {
		Interval: 300,
		Frames: []string{
			"🙈 ", "🙈 ", "🙉 ", "🙊 ",
		},
	},
	"hearts": {
		Interval: 100,
		Frames: []string{
			"💛 ", "💙 ", "💜 ", "💚 ", "❤️ ",
		},
	},
	"clock": {
		Interval: 100,
		Frames: []string{
			"🕛 ", "🕐 ", "🕑 ", "🕒 ", "🕓 ", "🕔 ", "🕕 ", "🕖 ",
			"🕗 ", "🕘 ", "🕙 ", "🕚 ",
		},
	},
	"earth": {
		Interval: 180,
		Frames: []string{
			"🌍 ", "🌎 ", "🌏 ",
		},
	},
	"material": {
		Interval: 17,
		Frames: []string{
			"█▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁", "██▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁", "███▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁", "████▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁", "██████▁▁▁▁▁▁▁▁▁▁▁▁▁▁", "██████▁▁▁▁▁▁▁▁▁▁▁▁▁▁", "███████▁▁▁▁▁▁▁▁▁▁▁▁▁", "████████▁▁▁▁▁▁▁▁▁▁▁▁",
			materialSpinnerAdvanceFrame, materialSpinnerAdvanceFrame, "██████████▁▁▁▁▁▁▁▁▁▁", "███████████▁▁▁▁▁▁▁▁▁", "█████████████▁▁▁▁▁▁▁", "██████████████▁▁▁▁▁▁", "██████████████▁▁▁▁▁▁", materialSpinnerFrame,
			materialSpinnerFrame, materialSpinnerFrame, "▁▁██████████████▁▁▁▁", "▁▁▁██████████████▁▁▁", "▁▁▁▁█████████████▁▁▁", "▁▁▁▁██████████████▁▁", "▁▁▁▁██████████████▁▁", "▁▁▁▁▁██████████████▁",
			"▁▁▁▁▁██████████████▁", "▁▁▁▁▁██████████████▁", "▁▁▁▁▁▁██████████████", "▁▁▁▁▁▁██████████████", "▁▁▁▁▁▁▁█████████████", "▁▁▁▁▁▁▁█████████████", "▁▁▁▁▁▁▁▁████████████", "▁▁▁▁▁▁▁▁████████████",
			"▁▁▁▁▁▁▁▁▁███████████", "▁▁▁▁▁▁▁▁▁███████████", "▁▁▁▁▁▁▁▁▁▁██████████", "▁▁▁▁▁▁▁▁▁▁██████████", "▁▁▁▁▁▁▁▁▁▁▁▁████████", "▁▁▁▁▁▁▁▁▁▁▁▁▁███████", "▁▁▁▁▁▁▁▁▁▁▁▁▁▁██████", "▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁█████",
			"▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁█████", "█▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁████", "██▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁███", "██▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁███", "███▁▁▁▁▁▁▁▁▁▁▁▁▁▁███", "████▁▁▁▁▁▁▁▁▁▁▁▁▁▁██", "█████▁▁▁▁▁▁▁▁▁▁▁▁▁▁█", "█████▁▁▁▁▁▁▁▁▁▁▁▁▁▁█",
			"██████▁▁▁▁▁▁▁▁▁▁▁▁▁█", "████████▁▁▁▁▁▁▁▁▁▁▁▁", materialSpinnerAdvanceFrame, materialSpinnerAdvanceFrame, materialSpinnerAdvanceFrame, materialSpinnerAdvanceFrame, "███████████▁▁▁▁▁▁▁▁▁", "████████████▁▁▁▁▁▁▁▁",
			"████████████▁▁▁▁▁▁▁▁", "██████████████▁▁▁▁▁▁", "██████████████▁▁▁▁▁▁", materialSpinnerFrame, materialSpinnerFrame, "▁▁▁█████████████▁▁▁▁", "▁▁▁▁▁████████████▁▁▁", "▁▁▁▁▁████████████▁▁▁",
			"▁▁▁▁▁▁███████████▁▁▁", "▁▁▁▁▁▁▁▁█████████▁▁▁", "▁▁▁▁▁▁▁▁█████████▁▁▁", "▁▁▁▁▁▁▁▁▁█████████▁▁", "▁▁▁▁▁▁▁▁▁█████████▁▁", "▁▁▁▁▁▁▁▁▁▁█████████▁", "▁▁▁▁▁▁▁▁▁▁▁████████▁", "▁▁▁▁▁▁▁▁▁▁▁████████▁",
			"▁▁▁▁▁▁▁▁▁▁▁▁███████▁", "▁▁▁▁▁▁▁▁▁▁▁▁███████▁", "▁▁▁▁▁▁▁▁▁▁▁▁▁███████", "▁▁▁▁▁▁▁▁▁▁▁▁▁███████", "▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁█████", "▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁████", "▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁████", "▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁████",
			"▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁███", "▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁███", "▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁██", "▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁██", "▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁██", "▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁█", "▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁█", "▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁█",
			"▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁", "▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁", "▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁", "▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁▁",
		},
	},
	"moon": {
		Interval: 80,
		Frames: []string{
			"🌑 ", "🌒 ", "🌓 ", "🌔 ", "🌕 ", "🌖 ", "🌗 ", "🌘 ",
		},
	},
	"runner": {
		Interval: 140,
		Frames: []string{
			"🚶 ", "🏃 ",
		},
	},
	"pong": {
		Interval: 80,
		Frames: []string{
			"▐⠂       ▌", "▐⠈       ▌", "▐ ⠂      ▌", "▐ ⠠      ▌", "▐  ⡀     ▌", "▐  ⠠     ▌", "▐   ⠂    ▌", "▐   ⠈    ▌",
			"▐    ⠂   ▌", "▐    ⠠   ▌", "▐     ⡀  ▌", "▐     ⠠  ▌", "▐      ⠂ ▌", "▐      ⠈ ▌", "▐       ⠂▌", "▐       ⠠▌",
			"▐       ⡀▌", "▐      ⠠ ▌", "▐      ⠂ ▌", "▐     ⠈  ▌", "▐     ⠂  ▌", "▐    ⠠   ▌", "▐    ⡀   ▌", "▐   ⠠    ▌",
			"▐   ⠂    ▌", "▐  ⠈     ▌", "▐  ⠂     ▌", "▐ ⠠      ▌", "▐ ⡀      ▌", "▐⠠       ▌",
		},
	},
	"shark": {
		Interval: 120,
		Frames: []string{
			"▐|\\____________▌", "▐_|\\___________▌", "▐__|\\__________▌", "▐___|\\_________▌", "▐____|\\________▌", "▐_____|\\_______▌", "▐______|\\______▌", "▐_______|\\_____▌",
			"▐________|\\____▌", "▐_________|\\___▌", "▐__________|\\__▌", "▐___________|\\_▌", "▐____________|\\▌", "▐____________/|▌", "▐___________/|_▌", "▐__________/|__▌",
			"▐_________/|___▌", "▐________/|____▌", "▐_______/|_____▌", "▐______/|______▌", "▐_____/|_______▌", "▐____/|________▌", "▐___/|_________▌", "▐__/|__________▌",
			"▐_/|___________▌", "▐/|____________▌",
		},
	},
	"dqpb": {
		Interval: 100,
		Frames: []string{
			"d", "q", "p", "b",
		},
	},
	"weather": {
		Interval: 100,
		Frames: []string{
			"☀️ ", "☀️ ", "☀️ ", "🌤 ", "⛅️ ", "🌥 ", "☁️ ", "🌧 ",
			"🌨 ", "🌧 ", "🌨 ", "🌧 ", "🌨 ", "⛈ ", "🌨 ", "🌧 ",
			"🌨 ", "☁️ ", "🌥 ", "⛅️ ", "🌤 ", "☀️ ", "☀️ ",
		},
	},
	"christmas": {
		Interval: 400,
		Frames: []string{
			"🌲", "🎄",
		},
	},
	"grenade": {
		Interval: 80,
		Frames: []string{
			"،   ", "′   ", " ´ ", " ‾ ", "  ⸌", "  ⸊", "  |", "  ⁎",
			"  ⁕", " ෴ ", "  ⁓", "   ", "   ", "   ",
		},
	},
	"point": {
		Interval: 125,
		Frames: []string{
			"∙∙∙", "●∙∙", "∙●∙", "∙∙●", "∙∙∙",
		},
	},
	"layer": {
		Interval: 150,
		Frames: []string{
			"-", "=", "≡",
		},
	},
	"betaWave": {
		Interval: 80,
		Frames: []string{
			"ρββββββ", "βρβββββ", "ββρββββ", "βββρβββ", "ββββρββ", "βββββρβ", "ββββββρ",
		},
	},
	"aesthetic": {
		Interval: 80,
		Frames: []string{
			"▰▱▱▱▱▱▱", "▰▰▱▱▱▱▱", "▰▰▰▱▱▱▱", "▰▰▰▰▱▱▱", "▰▰▰▰▰▱▱", "▰▰▰▰▰▰▱", "▰▰▰▰▰▰▰", "▰▱▱▱▱▱▱",
		},
	},
}

// spinnerNames lists spinner names in definition order.
var SpinnerNames = []string{
	"dots", "dots2", "dots3", "dots4", "dots5", "dots6",
	"dots7", "dots8", "dots9", "dots10", "dots11", "dots12",
	"dots8Bit", "line", "line2", "pipe", "simpleDots", "simpleDotsScrolling",
	"star", "star2", "flip", "hamburger", "growVertical", "growHorizontal",
	"balloon", "balloon2", "noise", "bounce", "boxBounce", "boxBounce2",
	"triangle", "arc", "circle", "squareCorners", "circleQuarters", "circleHalves",
	"squish", "toggle", "toggle2", "toggle3", "toggle4", "toggle5",
	"toggle6", "toggle7", "toggle8", "toggle9", "toggle10", "toggle11",
	"toggle12", "toggle13", "arrow", "arrow2", "arrow3", "bouncingBar",
	"bouncingBall", "smiley", "monkey", "hearts", "clock", "earth",
	"material", "moon", "runner", "pong", "shark", "dqpb",
	"weather", "christmas", "grenade", "point", "layer", "betaWave",
	"aesthetic",
}
