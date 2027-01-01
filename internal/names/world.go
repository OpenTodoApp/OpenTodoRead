package names

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// places are names of the world that languages write differently, so that what an Italian and an English source say of
// one country meets on one page: the key first, then its other writings. They are told to be places too. Names that are
// also something else (Georgia, Jordan, Turkey's "Turchia" only) are left out, or said only where they are not.
var places, placeWords, plainly = world(`
	united states = usa = us = u s = u s a = stati uniti = stati uniti d america = usas = vereinigte staaten = etats unis = estados unidos = eeuu = ee uu = сша = соединенные штаты
	united kingdom = uk = u k = gran bretagna = regno unito = great britain = britain = grossbritannien = vereinigtes konigreich = royaume uni = reino unido = великобритания = велика британія
	european union = eu = e u = ue = unione europea = europaische union = union europeenne = union europea = евросоюз = ес = єс = європейський союз
	europe = europa = европа = європа
	italy = italia = italien = italie = италия = італія
	france = francia = frankreich = франция = франція
	germany = germania = deutschland = allemagne = alemania = германия = німеччина
	spain = spagna = spanien = espagne = espana = испания = іспанія
	switzerland = svizzera = schweiz = suisse = suiza = швейцария = швейцарія
	austria = osterreich = autriche = австрия = австрія
	belgium = belgio = belgien = belgique = belgica = бельгия = бельгія
	netherlands = paesi bassi = olanda = niederlande = pays bas = paises bajos = holland = нидерланды = нідерланди
	poland = polonia = polen = pologne = польша = польща
	hungary = ungheria = ungarn = hongrie = hungria = венгрия = угорщина
	greece = grecia = griechenland = grece = греция = греція
	sweden = svezia = schweden = suede = suecia = швеция = швеція
	norway = norvegia = norwegen = norvege = noruega = норвегия = норвегія
	denmark = danimarca = danemark = dinamarca = дания = данія
	finland = finlandia = finnland = finlande = финляндия = фінляндія
	iceland = islanda = island = islande = islandia
	ireland = irlanda = irland = irlande = ирландия = ірландія
	romania = rumanien = roumanie = rumania = румыния = румунія
	serbia = serbien = serbie = сербия = сербія
	croatia = croazia = kroatien = croatie = croacia
	ukraine = ucraina = ucrania = украина = україна
	russia = russland = russie = rusia = россия = рф = росія
	belarus = bielorussia = weissrussland = bielorrusia = белоруссия = беларусь = білорусь
	turkey = turchia = turkei = turquie = turquia = turkiye = турция = туреччина
	israel = israele = израиль = ізраїль
	palestine = palestina = palastina = палестина
	gaza = gaza strip = striscia di gaza = gazastreifen = bande de gaza = franja de gaza = газа
	lebanon = libano = libanon = liban = ливан = ліван
	syria = siria = syrien = syrie = сирия = сирія
	iraq = irak = ирак = ірак
	iran = иран = іран
	saudi arabia = arabia saudita = saudi arabien = arabie saoudite = саудовская аравия = саудівська аравія
	egypt = egitto = agypten = egypte = egipto = египет = єгипет
	libya = libia = libyen = libye = ливия = лівія
	morocco = marocco = marokko = maroc = marruecos
	south africa = sudafrica = sudafrika = afrique du sud = юар
	china = cina = chine = китай
	japan = giappone = japon = япония = японія
	south korea = corea del sud = sudkorea = coree du sud = corea del sur = южная корея = південна корея
	north korea = corea del nord = nordkorea = coree du nord = corea del norte = кндр = північна корея = северная корея
	india = indien = inde = индия = індія
	australia = australien = australie = австралия = австралія
	new zealand = nuova zelanda = neuseeland = nouvelle zelande = nueva zelanda
	canada = kanada = канада
	mexico = messico = mexiko = mexique = мексика
	brazil = brasile = brasilien = bresil = brasil = бразилия = бразилія
	argentina = argentinien = argentine = аргентина
	colombia = kolumbien = colombie
	venezuela = венесуэла = венесуела
	chile = cile = chili
	cuba = kuba = куба
	africa = afrika = afrique = африка
	asia = asien = asie = азия = азія
	london = londra = londres = лондон
	paris = parigi = париж
	berlin = berlino = берлин = берлін
	rome = roma = rom = рим
	milan = milano = mailand = милан = мілан
	venice = venezia = venedig = venise = venecia
	florence = firenze = florenz = florencia
	naples = napoli = neapel = napoles
	turin = torino
	munich = monaco di baviera = munchen
	vienna = wien = vienne = viena = вена = відень
	brussels = bruxelles = brussel = bruselas = брюссель
	geneva = ginevra = genf = geneve = ginebra = женева
	zurich = zurigo = zurich
	moscow = mosca = moskau = moscou = moscu = москва
	kyiv = kiev = kiew = киев = київ = києва
	warsaw = varsavia = warschau = varsovie = varsovia = варшава
	athens = atene = athen = athenes = atenas
	beijing = pechino = peking = pekin = пекин = пекін
	tokyo = tokio = токио = токіо
	jerusalem = gerusalemme = jerusalen = иерусалим = єрусалим
	new york = nueva york = нью йорк = new york city = nyc
	white house = casa bianca = weisses haus = weisse haus = maison blanche = casa blanca = белый дом = білий дім
	kremlin = cremlino = kreml = кремль
	nato = otan = нато
	united nations = un = onu = nazioni unite = vereinte nationen = nations unies = naciones unidas = оон
	los angeles = l a
	las vegas
	san francisco
	new delhi = nuova delhi = neu delhi
	new jersey
	new mexico
	new orleans
	new hampshire
	new england
	north carolina
	south carolina
	north dakota
	south dakota
	west virginia
	el salvador
	hong kong
	silicon valley`)

// notPlaces are in the list above for their writings, and are not places.
var notPlaces = set(`nato`)

// world reads the list: the key of each writing, and the first words of those that start as a common word does.
func world(list string) (writings map[string]string, starts map[string]bool, whole map[string][]string) {
	writings, starts, whole = map[string]string{}, map[string]bool{}, map[string][]string{}
	for _, line := range strings.Split(strings.TrimSpace(list), "\n") {
		all := strings.Split(line, "=")
		key := plainKey(all[0])
		for _, w := range all {
			k := plainKey(w)
			writings[k] = key
			whole[k] = append(whole[k], strings.TrimSpace(w))
			if first, _, more := strings.Cut(k, " "); more {
				starts[first] = true
			}
		}
	}
	return writings, starts, whole
}

// Shown is how a name stands alone: a place that a Slavic language declines ("України") as its dictionary has it
// ("Україна"). Any other stays as it is written.
func Shown(name string) string {
	first, _ := utf8.DecodeRuneInString(name)
	if !unicode.Is(unicode.Cyrillic, first) || strings.Contains(name, " ") {
		return name
	}
	forms := plainly[plainKey(name)]
	if len(forms) == 0 || slices.Contains(forms, strings.ToLower(name)) {
		return name
	}
	// Of Russian and Ukrainian, the one that shares more of the word.
	best, most := "", -1
	for _, f := range forms {
		n := 0
		for a, b := []rune(strings.ToLower(name)), []rune(f); n < len(a) && n < len(b) && a[n] == b[n]; n++ {
		}
		if n > most {
			best, most = f, n
		}
	}
	r, size := utf8.DecodeRuneInString(best)
	return string(unicode.ToUpper(r)) + best[size:]
}

// given are first names, in the languages Read is used in most: a name of two words or three that starts with one is a
// person's, unless the text says otherwise.
var given = stemmed(`
	aaron adam adrian alan albert alberto alejandro alessandra alessandro alessia alex alexander alexandra alexandre alexei alexis alfred alice alicia
	alison amanda amy ana andrea andreas andrew andy angela angelo anita ann anna anne annie anthony antoine anton antonella antonio
	antony arthur ashley barack barbara barry beatrice ben benedetta benjamin bernard bernie beth bill billy bob boris brad brandon brian brigitte bruce
	bruno bryan carl carla carlo carlos carmen carol caroline catherine cecilia charles charlie chiara chris christian christina christine
	christoph christopher claire clara claudia claudio colin cory craig cristiano cristina dan daniel daniela daniele dario darren dave david
	davide dean deborah denis dennis diana diane diego dmitri dmitry dominic dominique don donald doug douglas dylan ed eduardo edward elena eleonora eli
	elisa elisabeth elizabeth elly elon emily emma emmanuel enrico eric erica erik ernesto esther eugene eva evan federica federico felipe felix
	fernando filippo fiona florian francesca francesco francis francisco franco francois frank franz fred frederic friedrich gabriel gabriele gary
	gavin gemma george georges georgia geoffrey gerald gerard gerhard giacomo gianluca gianni giorgia giorgio giovanna giovanni giulia giulio giuseppe
	glenn gordon graham greg gregory greta guido gustavo hannah hans harold harry heather heidi heinrich helen helena henry herbert hillary holly howard hugh hugo ian
	igor ilaria ilya ingrid irene isaac isabel isabella ivan jack jackie jacob jacques jake jamal james jamie jan jane janet jared jason javier jay
	jean jeff jeffrey jennifer jenny jens jensen jeremy jerome jerry jesse jessica jill jim jimmy joan joanna joao joe joel joerg johan johann johannes john johnny jon
	jonas jonathan jorg jorge jose joseph josh joshua juan judith julia julian julie julien jurgen justin kamala karen karl karoline kate katherine kathy katie keir
	keith kelly ken kenneth kevin kim klaus kristen kurt kyle lars laura lauren laurent lawrence lea leo leon leonardo leonid leslie liam linda linus lisa liz lorenzo
	louis louise luc luca lucas lucia luciano lucy luigi luis luiz luke lukas maggie manfred manuel marc marcel marcello marco marcus margaret maria marie marina mario marion
	marjorie mark markus martha martin martina mary massimo matt matteo matthew matthias maurizio mauro max maya megan melania melinda mette michael michel michela michele
	michelle miguel mikael mike mikhail mitch mohamed mohammad mohammed monica morgan muhammad nadia nancy narendra natalia natalie nathan neil nicholas nick nicola nicolas nicole nigel nikolai nina
	noah noam nora norman olaf oleg oleksandr olga oliver olivia olivier omar oscar otto pablo paola paolo pascal pat patricia patrick paul paula pedro penny pete peter petra phil philip
	philippe pier pierre pietro rachel ralph ray raymond rebecca reid renata renzo ricardo riccardo richard rick rob robert roberta roberto robin rodrigo roger roland ronald rosa ross roy ruben rupert russell
	ruth ryan salvatore sam samantha samuel sandra sara sarah satya scott sean sebastian serena serge sergei sergey sergio seth shaun shane sharon sheryl silvia silvio simon simona simone sofia sonia sophie stefan stefania stefano steffen stella stephanie stephen steve steven
	stuart sue sundar susan susanne sven sylvia taylor ted teresa terry theo theresa thierry thomas tiffany tim timothy tina tobias todd tom tommaso tommy tony travis tucker tyler umberto ursula valentina valeria vanessa vera veronica
	victor victoria viktor vincent vincenzo virginia vittorio vivian vladimir volker volodymyr walter warren wendy werner wilhelm will william wolfgang xavier yann yulia yuri yves zoe
	александр алексей анастасия андрей анна антон артем борис валерий василий виктор виталий владимир владислав вячеслав геннадий георгий григорий
	дарья денис дмитрий дональд евгений екатерина елена иван игорь илья ирина кирилл константин максим марина мария михаил наталья никита николай олег ольга
	павел петр роман светлана сергей станислав татьяна юлия юрий андрій валерій василь віталій володимир дмитро євген іван ігор катерина кирило костянтин
	максим марія микола михайло наталія олександр олексій олена павло петро руслан сергій тарас юлія юрій`)

// alsoPlaces are first names that, on their own, are more often a place.
var alsoPlaces = set(`georgia virginia florence jordan paris`)

func stemmed(all string) map[string]bool {
	m := map[string]bool{}
	for w := range set(all) {
		m[bare(w)] = true
	}
	return m
}
