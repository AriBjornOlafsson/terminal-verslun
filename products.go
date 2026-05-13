package main

type Product struct {
	Name        string
	Description string
	Price       int // ISK
	Emoji       string
}

type CartItem struct {
	Product  Product
	Quantity int
}

var catalog = []Product{
	{
		Name:        "Skyr Deluxe",
		Description: "Íslenskt skyr, þykkt og kremkennt. 500g dós.\nFullkomið með bláberjum eða beint úr dósinni\nklukkan 2 að nóttu.",
		Price:       890,
		Emoji:       "🥛",
	},
	{
		Name:        "Pylsur 6-pack",
		Description: "Dásamlegar íslenskar pylsur. Inniheldur 6 pylsur\nog fullt meðlæti: remúlaði, sinnep,\nhráir og steiktir laukar.",
		Price:       1490,
		Emoji:       "🌭",
	},
	{
		Name:        "Hákarl Tin",
		Description: "Rotinn grænlenskur hákarl. Þroskaður í 6 mánuði.\nLyktar eins og ammóníak. Bragðast eins og ævintýri.\nEkki fyrir þá sem eru með veikt hjarta.",
		Price:       2200,
		Emoji:       "🦈",
	},
	{
		Name:        "Brennivín",
		Description: "Svarti dauðinn. 500ml.\nKúmensbragðað aquavit. Hefðbundinn félagi\nhákarlsins að borði.",
		Price:       3490,
		Emoji:       "🍶",
	},
	{
		Name:        "Kleinur",
		Description: "Hefðbundnar íslenskar kleinur. Poki með 12 stykkjum.\nSteiktar í smjörvi, ríflega þaktar sykri.\nOmmulegar samþykktar.",
		Price:       750,
		Emoji:       "🍩",
	},
	{
		Name:        "Eldfjallasalt",
		Description: "Flögusalt úr íslenskum jarðhitaæðum. 100g.\nHraunsvört útgáfa. Lokakrydd fyrir þá\nsem hafa smekk fyrir góðum mat.",
		Price:       1990,
		Emoji:       "🌋",
	},
	{
		Name:        "Lopapeysa",
		Description: "Handprjónuð íslensk lopapeysa úr einni stærð: hlý.\nMunstur: hefðbundið. Afhending: hæg,\neins og jökull á ferð.",
		Price:       18900,
		Emoji:       "🧶",
	},
}
