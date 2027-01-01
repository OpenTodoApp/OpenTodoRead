package names

import (
	"strings"

	"github.com/OpenTodoApp/OpenTodoRead/internal/words"
)

// The words that decide what a capital letter means, folded, in the languages Read is used in most. They are few on
// purpose: what an article itself shows (the same word written small) decides the rest.
var (
	// common are words that open a sentence, a heading or a button, and are never a name on their own.
	common = set(`
		i a an the this that these those it its he his she her hers they their theirs we our ours you your yours my mine me us
		and but or nor so yet if then than because since while when where why how what who whom whose which whether although though
		as at by for from in into of off on onto out over per to toward towards under until up upon via with within without about
		above across after against along among around before behind below beneath beside besides between beyond despite down during
		except inside like near outside past through throughout also another any anyone anything both each either else enough even
		ever every everyone everything few first second third last later latest least less little many maybe meanwhile more moreover
		most much neither never new next no nobody none not nothing now old one once only other others otherwise own perhaps please
		rather same several should some someone something soon still such there therefore here thus today together tomorrow tonight
		too two three four five six seven eight nine ten hundred thousand million billion usually very well whatever yes yesterday however instead indeed
		is are was were be been being am do does did done have has had having can could may might must shall will would let lets
		get got go going make made take read see look say said says tell ask use using find found know think want need keep give
		show watch click subscribe sign follow share comment comments continue reading listen download update updated correction
		photo photograph image images video credit source via advertisement sponsored related editor note article story chapter part
		section figure table appendix step day week month year years time people thanks thank hello hi ok okay dear welcome good
		great big best better early late long short high low full free open according based given looking working speaking asked
		introducing announcing meet join building inside understanding learn discover explore welcome don doesn didn isn aren wasn won wouldn couldn shouldn hasn haven hadn ain
		there dear thank today's here's new just again always almost already often sometimes especially finally currently recently previously originally additionally
		unfortunately similarly specifically generally essentially consider start stop set add run check note tip example examples
		question questions answer answers summary conclusion introduction overview background results details features pros cons
		il lo la i gli le un uno una l d di del dello della dei degli delle da dal dallo dalla dai dagli dalle in nel nello nella
		nei negli nelle su sul sullo sulla sui sugli sulle con per tra fra a al allo alla ai agli alle e ed o od ma se non che chi
		cui come dove quando perche quindi dunque anche ancora pero invece mentre poi dopo prima durante secondo contro senza verso
		oggi ieri domani ora adesso qui qua li la sempre mai gia solo soltanto molto molti molte poco pochi tanto troppo tutto tutti
		tutta tutte ogni alcuni alcune altro altri altra altre questo questa questi queste quello quella quelli quelle quel quei
		suo sua suoi sue loro nostro nostra io tu lui lei noi voi essere stato stata sono siamo era erano sara ha hanno aveva
		c ci si ne mi ti vi ecco cosi infatti inoltre intanto infine forse certo leggi guarda ascolta foto fonte articolo nuovo nuova
		nuovi nuove grande due tre quattro cinque sei sette otto nove dieci mille milioni miliardi anno anni giorno giorni
		der die das den dem des ein eine einer einem einen eines und oder aber doch denn sondern wenn weil dass ob als wie wo wer
		was wann warum wieso ich du er sie es wir ihr mein dein sein unser euer kein keine nicht nur auch noch schon sehr so zu zum
		zur von vom bei beim mit nach seit aus auf an am im ins fur gegen ohne um uber unter vor hinter neben zwischen durch wahrend
		heute gestern morgen jetzt hier dort dann damit dabei dazu daher deshalb trotzdem jedoch allerdings bereits etwa rund mehr
		viele alle alles andere ist sind war waren hat haben hatte wird werden wurde kann soll muss laut neue neuer neues zwei drei
		vier mitte ende anfang uhr euro prozent millionen milliarden jahre jahr bild quelle foto
		le la les un une des du de au aux et ou mais donc or ni car si que qui quoi dont ou quand comment pourquoi ce cet cette ces
		son sa ses leur leurs mon ma mes ton ta tes notre nos votre vos je tu il elle on nous vous ils elles ne pas plus moins tres
		tout tous toute toutes dans sur sous avec sans pour par entre vers chez depuis pendant avant apres selon aujourd hier demain
		ici la est sont etait a ont avait sera lire voir
		el los las una unos unas del al y e o u pero sino porque cuando donde como quien cual este esta estos estas ese esa esos esas
		su sus mi mis tu tus nuestro nuestra yo ella nosotros ellos ellas no si tambien ya muy mas menos todo todos toda todas en con
		sin sobre entre hasta desde hacia segun durante tras ante bajo para por es son era fue ha han hay lee ver asi aun solo
		o os a as um uma uns umas do dos da das no nos na nas e ou mas se nao que quem como quando onde porque com sem sobre entre
		в во на и а но или что как где когда кто это этот эта эти он она они мы вы я ты не ни за из от до по при про для с со у о
		об к ко же ли бы так там тут все всех его ее их ему был была были есть если еще уже только также после перед между через
		однако поэтому сегодня вчера завтра сейчас теперь новый новая новые фото видео источник читайте подробнее
		та й або що як де коли хто це цей ця ці він вона вони ми ви не ні за із зі від до при про для є був була були якщо ще вже
		тільки також після перед між через однак тому сьогодні вчора завтра зараз новий нова нові відео джерело читайте`)

	// calendar are days and months, and what goes with a date.
	calendar = set(`
		monday tuesday wednesday thursday friday saturday sunday january february march april june july august september october
		november december jan feb mar apr jun jul aug sep sept oct nov dec christmas easter spring summer autumn winter
		lunedi martedi mercoledi giovedi venerdi sabato domenica gennaio febbraio marzo aprile maggio giugno luglio agosto settembre
		ottobre novembre dicembre natale pasqua
		montag dienstag mittwoch donnerstag freitag samstag sonnabend sonntag januar februar marz mai juni juli august september
		oktober november dezember weihnachten ostern
		lundi mardi mercredi jeudi vendredi samedi dimanche janvier fevrier mars avril juin juillet aout septembre octobre novembre
		decembre noel
		lunes martes miercoles jueves viernes sabado domingo enero febrero marzo abril mayo junio julio agosto septiembre octubre
		noviembre diciembre navidad
		gmt utc cet cest est edt pst pdt bst am pm`)

	// peoples are adjectives of a people or a language, which are written large in English and say where someone is from, not who.
	peoples = set(`
		american americans british briton britons english french german germans italian italians spanish portuguese dutch belgian
		swiss austrian swedish norwegian danish finnish polish czech slovak hungarian romanian bulgarian greek turkish turks russian
		russians ukrainian ukrainians belarusian chinese japanese korean koreans indian indians pakistani pakistanis afghan afghans
		iranian iranians iraqi iraqis israeli israelis palestinian palestinians syrian syrians lebanese jordanian saudi saudis
		yemeni egyptian egyptians libyan tunisian algerian moroccan african africans nigerian kenyan ethiopian sudanese somali
		mexican mexicans canadian canadians brazilian brazilians argentine argentinian chilean colombian venezuelan venezuelans cuban
		peruvian australian australians kiwi vietnamese thai indonesian filipino malaysian taiwanese irish scottish scots welsh european
		europeans asian asians latin arab arabs arabic hebrew jewish jews jew christian christians muslim muslims islamic catholic
		catholics protestant orthodox buddhist hindu western eastern northern southern central middle republican republicans democrat
		democrats democratic conservative conservatives liberal liberals labour tory tories western nazi nazis roman
		deutsche deutscher deutschen deutsches`)

	// roles come before the name of a person, and are not part of it.
	roles = set(`
		mr mrs ms miss mx dr prof professor sir dame lord lady president vice prime minister premier chancellor senator sen rep
		representative congressman congresswoman governor gov mayor secretary ambassador judge justice attorney general colonel col
		captain capt lieutenant lt sergeant sgt officer detective king queen prince princess pope cardinal bishop archbishop rabbi
		imam sheikh ayatollah emperor ceo cto cfo coo chairman chairwoman chair founder cofounder director chief coach manager
		author writer journalist reporter editor actor actress singer director-general spokesman spokeswoman spokesperson
		signor signora dott dottor dottoressa ing avv presidente vicepresidente ministro ministra premier cancelliere senatore
		senatrice deputato deputata onorevole sindaco sindaca governatore governatrice segretario segretaria direttore direttrice
		professore professoressa giudice generale colonnello capitano re regina principe principessa papa cardinale vescovo
		amministratore fondatore fondatrice scrittore scrittrice giornalista attore attrice regista
		herr frau prasident prasidentin bundesprasident bundeskanzler bundeskanzlerin kanzler kanzlerin minister ministerin
		ministerprasident ministerprasidentin bundesminister bundesministerin aussenminister innenminister finanzminister
		verteidigungsminister burgermeister burgermeisterin prasidenten chef chefin vorsitzender vorsitzende
		monsieur madame mme ministre president presidente maire roi reine pape
		senor senora presidenta alcalde alcaldesa rey reina ministro ministra
		президент премьер премер министр мэр генерал полковник король королева глава директор депутат
		прем'єр міністр мер король голова депутат`)

	// companies end the name of a company, and are not part of what people call it.
	companies = set(`inc incorporated corp corporation ltd limited llc plc gmbh ag spa srl sas sarl bv nv oy ab co`)

	// institutions open a name that goes on after "of": University of Oxford, Banca d'Italia.
	institutions = set(`
		academy agency association bank board bureau center centre chamber church college commission committee confederation
		congress council court department embassy faculty federation foundation house institute institution journal league library
		ministry museum national office order organisation organization parliament party republic school secretariat senate society
		state states supreme tower union united university world city district bay gulf isle lake mount sea strait duke house declaration
		accademia agenzia associazione banca camera centro chiesa comitato commissione comune confederazione consiglio corte
		dipartimento federazione fondazione istituto lega ministero movimento museo ordine organizzazione palazzo parlamento partito
		procura repubblica scuola senato societa stati stretto teatro tribunale ufficio unione universita striscia monte lago isola castello
		academie agence assemblee association banque chambre comite commission conseil cour ecole federation fondation institut
		ministere musee parti republique societe syndicat tribunal union universite mer
		academia agencia asamblea asociacion banco camara comision comite congreso consejo corte escuela federacion fundacion
		instituto ministerio museo partido republica senado sindicato sociedad tribunal union universidad estrecho franja`)

	// organisations are words that, in a name, say that it is one.
	organisations = set(`
		academy agency association bank bureau college commission committee confederation council department federation foundation
		institute institution ministry organisation organization parliament party senate society university union court corporation
		company companies group holdings times post news press journal airlines airways motors systems technologies labs studios
		ventures partners capital records university museum club united fc
		accademia agenzia associazione banca comitato commissione confederazione consiglio corte dipartimento federazione fondazione
		istituto lega ministero movimento museo organizzazione parlamento partito procura senato tribunale universita
		bundestag bundesrat bundesamt ministerium universitat verband partei verein bundesregierung bundeswehr
		academie agence association banque comite commission conseil ecole federation fondation institut ministere musee parti
		universite asociacion banco comision congreso consejo federacion fundacion instituto ministerio partido universidad`)

	// particles join the parts of a person's name: Ursula von der Leyen.
	particles = set(`von van der den zu de da di du dos das bin ibn al el la le ter ten`)

	// joins go on after an institution: Bank of England, Ministero della Salute.
	joins = set(`of for and the di del dello della dei degli delle d dell per e de du des la le les l der fur und y el los las pour`)

	// elided are the words that lose their last letter before a vowel: l'Europa, dell'Economia.
	elided = set(`l d dell all nell sull dall coll un quest quell qu c s n j m t jusqu lorsqu puisqu`)

	// noise are names of what surrounds an article rather than of what it is about.
	noise = set(`internet web online email e-mail newsletter podcast wifi wi-fi url html css pdf faq tv diy lol btw imo tldr tl ps
		getty images shutterstock unsplash ap afp photo rss ok id ai ia ki api apis ceo ceos cto usb gps sms atm dna app apps
		ui ux ip http https pc pcs ca pr pin ipo led urls json mb gb tb hr cve cves cpu cpus gpu gpus ram ssd sql xml csv svg png jpg hd usd eur ii iii iv vi vii
		paese paesi governo government governments gobierno ejecutivo regierung gouvernement countries country tech links events agents enterprise pro power sole
		menschen community team teams world earth internet god sir nation amendment act constitution head kids business security news media science
		stato stati terra mondo mercato casa piazza via sigla opening comments points article company companies workers frontier
		правительство министерства министерство президиум уряд країни стране
		q&a ama iirc aka eg ie etc vs isbn doi cc`)

	german = set(`und der die das nicht ist auch mit sich auf fur eine wird`)
)

func set(all string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(all) {
		m[words.Fold(w)] = true
	}
	return m
}

// renowned are organisations that nearly everyone's articles name alone, with no word that says what they are. Those whose
// name is also something else in some language ("Orange", "Total") are left out.
var renowned = set(`openai google alphabet microsoft amazon apple meta nvidia anthropic deepmind facebook instagram whatsapp
	youtube twitter tiktok bytedance netflix spotify reddit wikipedia wikimedia mozilla github gitlab ibm intel amd qualcomm tsmc
	samsung sony nintendo huawei xiaomi alibaba tencent baidu deepseek oracle salesforce adobe cisco lenovo paypal
	tesla spacex boeing airbus uber airbnb volkswagen bmw toyota renault ferrari stellantis nasa esa nato onu unicef unesco oms
	fbi cia nsa fda ftc eff bbc cnn nbc cbs reuters bloomberg politico axios ansa rai ikea disney walmart ryanair eni enel
	uefa fifa nba nfl cern gazprom`)
