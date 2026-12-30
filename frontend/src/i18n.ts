import { ref, watch } from 'vue'
import { serverMessages, serverPatterns } from './serverMessages'

export type Language = 'sl' | 'en'
export const language = ref<Language>('sl')

// The login screen has no profile yet, so it uses the last language on this device.
// On a new device there is none and the server decides (DEFAULT_LANGUAGE).
const languageKey = 'prizma-language'
export const rememberedLanguage = (): Language | undefined => {
  try { return (['sl', 'en'] as const).find((value) => value === localStorage.getItem(languageKey)) } catch { return undefined }
}
export const rememberLanguage = (value: Language): void => {
  try { localStorage.setItem(languageKey, value) } catch { /* Private mode: the login screen uses the language of the server. */ }
}

// The keys are the original Slovenian interface copy. User supplied names and
// transaction notes are never changed in storage.
const english: Record<string, string> = {
  'osebne finance': 'personal finance', 'Pripravljam prijavo …': 'Preparing sign in …',
  'Zaseben dostop': 'Private access', 'Prijava': 'Sign in', 'Prijavi se za ogled svojih finančnih podatkov.': 'Sign in to view your financial data.',
  'Uporabniško ime': 'Username', 'Geslo': 'Password', 'Prijavljam …': 'Signing in …', 'Prijavi se': 'Sign in',
  'ali': 'or', 'Nadaljuj kot gost': 'Continue as guest', 'Ogled namišljenih podatkov · brez možnosti urejanja': 'Explore sample data · read only',
  'Pregled': 'Overview', 'Transakcije': 'Transactions', 'Gorivo': 'Fuel', 'Naložbe': 'Investments', 'Računi': 'Accounts', 'Prenosi': 'Transfers',
  'Tekoče naročnine': 'Recurring payments', 'Kategorije': 'Categories', 'Profil': 'Profile',
  'Glavna navigacija': 'Main navigation', 'Odjavi se': 'Sign out', 'Odpri meni': 'Open menu', 'Meni': 'Menu',



  'Demo profil z namišljenimi podatki · samo za ogled.': 'Demo profile with sample data · read only.',
  'Časovno obdobje': 'Time period', 'Mesec': 'Month', 'Leto': 'Year', 'Mesec pregleda': 'Overview month', 'Leto pregleda': 'Overview year',
  'Dodaj račun': 'Add account', 'Nova kategorija': 'New category', 'Nov tekoči zapis': 'New recurring entry',
  'Shrani profil': 'Save profile', 'Shrani ceno': 'Save price', 'Uvozi banko': 'Import bank', 'Uvozi CSV': 'Import CSV',
  'Nova transakcija': 'New transaction', 'Stanje računov': 'Account balances',
  'Skupno premoženje': 'Net worth', 'Gotovina': 'Cash', 'Bančni računi': 'Bank accounts',
  'Denarni tok': 'Cash flow', 'Prihodki': 'Income', 'Odhodki': 'Expenses', 'Naloženo': 'Invested',
  'prispevki': 'contributions', 'stopnja varčevanja': 'savings rate',
  'Seštevek od začetka meseca': 'Running total for the month', 'Prihodki in odhodki': 'Income and expenses', 'Poraba po kategorijah': 'Spending by category',
  'Zadnji zapisi': 'Latest entries', 'Nedavne transakcije': 'Recent transactions', 'Prikaži vse': 'View all',
  'V tem obdobju ni zapisov': 'No entries in this period',
  'Vse': 'All', 'Vsi meseci': 'All months', 'Vse vrste': 'All types', 'Vse kategorije': 'All categories',
  'Vsi računi': 'All accounts', 'Izbrano obdobje': 'Selected period', 'Račun / pot': 'Account / route',
  'Dejanja': 'Actions', 'Datum': 'Date', 'Zapis': 'Entry', 'Vrsta': 'Type', 'Račun': 'Account',
  'Za izbrane filtre ni zapisov': 'No entries match these filters',
  'Izberi drugo leto, mesec ali spremeni ostale filtre.': 'Choose another year, month or adjust the filters.',
  'Obdobje': 'Period', 'Od': 'From', 'Do': 'To', 'Gibanje cen': 'Price trend', 'NMB 95 in dizel': 'Petrol 95 and diesel',
  'Ročni zajem': 'Manual entry', 'Dodaj referenčno ceno': 'Add reference price', 'Referenčne cene': 'Reference prices',
  'Še ni cen': 'No prices yet', 'Dodaj prvo ceno, da začneš graditi zgodovino.': 'Add the first price to start your history.',
  'Poraba': 'Spending', 'Tvoja tankanja': 'Your refuelling', 'Plačano': 'Paid', 'Referenčna cena na datum': 'Reference price on date',
  'Tankanj še ne prepoznamo': 'No refuelling entries detected yet',
  'V opombo ali kategorijo transakcije napiši npr. »Gorivo Petrol«, »Bencin« ali »Dizel«.': 'Add “Fuel Petrol”, “Petrol” or “Diesel” to a transaction note or category.',
  'Ročno potrjena vrednost portfolia': 'Manually confirmed portfolio value', 'Nakupna vrednost': 'Purchase value',
  'Ocenjeni donos': 'Estimated return', 'Stroški nakupov': 'Purchase fees', 'Instrumenti v portfoliu': 'Portfolio instruments',
  'Instrumenti': 'Instruments', 'Kam investiraš': 'Where you invest',
  'Uredi / odstrani': 'Edit / remove', 'Kupljene enote': 'Units purchased',
  'Povp. nakupna cena': 'Average purchase price', 'Trenutna vrednost': 'Current value', 'Vrednotenje': 'Valuation',
  'Avtomatizacija': 'Automation', 'Viri naložb': 'Investment sources', 'Obrestno-obrestni učinek': 'Compound interest',
  'Ocena čez 5, 10 in 15 let': 'Projection over 5, 10 and 15 years', 'Prikaži v današnji kupni moči': 'Show in today’s purchasing power',
  'Ocenjeni mesečni vložek': 'Estimated monthly contribution',
  'Čez 5 let · 7 %': 'In 5 years · 7%', 'Čez 10 let · 7 %': 'In 10 years · 7%', 'Čez 15 let · 7 %': 'In 15 years · 7%',
  'Zadnje naložbe': 'Recent investments', 'Dodaj naložbo': 'Add investment', 'Vsa sredstva': 'All assets',
  'Aktiven': 'Active', 'Spremljanje od': 'Tracking since', 'Začetno': 'Opening', 'Uskladi stanje': 'Reconcile balance', 'Odstrani': 'Remove',
  'Mesečni prilivi': 'Monthly income', 'Mesečni odlivi': 'Monthly expenses', 'Mesečne naložbe': 'Monthly investments',
  'Prosti denarni tok': 'Free cash flow', 'Tekoči prilivi in odlivi': 'Recurring income and expenses',
  'Vsak mesec': 'Every month', 'Naslednji zapis': 'Next entry', 'Aktivno': 'Active', 'Ustavljeno': 'Paused',
  'Aktivni uporabnik': 'Active user', 'Valuta': 'Currency', 'Jezik': 'Language', 'Časovni pas': 'Time zone',
  'Osnovni podatki': 'Basic details', 'Osebni profil': 'Personal profile',
  'Prikazno ime': 'Display name', 'Začetnice': 'Initials',
  'Skrbnik': 'Administrator', 'Nov uporabnik': 'New user', 'Začasno geslo': 'Temporary password',
  'Ustvarjam …': 'Creating …', 'Ustvari uporabnika': 'Create user', 'Bližnjice': 'Shortcuts', 'API ključi': 'API keys',
  'Ime ključa': 'Key name', 'Ustvari ključ': 'Create key', 'Nov ključ — prikazan je samo zdaj': 'New key — shown only now',
  'Nov API ključ': 'New API key', 'Kopiraj': 'Copy',
  'Prekliči': 'Cancel', 'Prekliči ključ': 'Revoke key', 'Ni aktivnih ključev.': 'No active keys.',
  'Nastavitev Apple Shortcuts': 'Apple Shortcuts setup',
  'Aktivne': 'Active', 'na voljo pri novem vnosu': 'available for new entries', 'aktivnih kategorij porabe': 'active spending categories',
  'Skrite': 'Hidden', 'ohranijo vso preteklo zgodovino': 'retain their full history', 'Upravljanje': 'Manage',
  'Skrij uporabljeno kategorijo, izbriši pa le prazno.': 'Hide a used category; delete only an empty one.',
  'Sistemska kategorija': 'System category', 'Sistemska kategorija mora ostati aktivna': 'System category must remain active',
  'Aktivna': 'Active', 'Skrita': 'Hidden', 'Ime računa': 'Account name', 'Bančni račun': 'Bank account',
  'Naložbeni račun': 'Investment account', 'Začetno stanje': 'Opening balance', 'Dejansko stanje na računu': 'Actual account balance',
  'Spremljaj stanje od': 'Track balance from', 'Shrani uskladitev': 'Save reconciliation',
  'Transakcije pred datumom uskladitve ostanejo v zgodovini, vendar ne spreminjajo stanja tega računa.': 'Transactions before the reconciliation date remain in history but do not change this account’s balance.',
  'Uredi instrument': 'Edit instrument', 'Ime': 'Name', 'Simbol': 'Symbol', 'Ponudnik': 'Provider', 'Razred naložbe': 'Asset class',
  'Trg': 'Market', 'Način izplačila': 'Distribution policy', 'Tveganje (0–7)': 'Risk (0–7)',
  'Datum vrednotenja': 'Valuation date', 'Vir vrednotenja': 'Valuation source', 'Odstrani ali združi': 'Remove or merge',
  'Instrument ima povezane naložbe ali mesečni urnik. Združi ga z drugim instrumentom, da se ti zapisi ohranijo.': 'This instrument has linked investments or a monthly schedule. Merge it with another instrument to keep those entries.',
  'Odstrani instrument': 'Remove instrument', 'Združi v instrument': 'Merge into instrument', 'Izberi instrument': 'Select instrument',
  'Združi in odstrani': 'Merge and remove', 'Banka': 'Bank', 'Uvozi bančni dokument': 'Import bank document',

  'Sistemska kategorija skrbi za pravilno delovanje prenosov ali naložb. Spremeniš lahko njeno barvo in vrstni red.': 'System categories keep transfers and investments working. You can change their colour and order.',
  'Tip': 'Type', 'Prenos': 'Transfer', 'Barva': 'Colour', 'Vrstni red': 'Sort order', 'Na voljo pri vnosu': 'Available for entries',
  'V izbranem obdobju še ni odhodkov.': 'No expenses in the selected period.', 'skupaj': 'total',
  'Za izbrano obdobje še ni podatkov o cenah.': 'No price data for the selected period.',
  'Za izbrano obdobje še ni podatkov.': 'No data for the selected period.',
  'CSV uvoz': 'CSV import', 'Uvozi transakcije': 'Import transactions',
  'vseh vrstic': 'total rows', 'pripravljenih': 'ready', 'podvojenih': 'duplicates', 'z napako': 'with errors', 'Predogled': 'Preview',
  'Samodejni mesečni zapis': 'Automatic monthly entry', 'Naziv': 'Title', 'Dan v mesecu': 'Day of month',
  'V portfolio': 'To portfolio', 'Od meseca': 'From month', 'Do meseca': 'Until month', '(neobvezno)': '(optional)',
  'Samodejno ustvarjanje transakcij': 'Create transactions automatically',
  'Način vnosa': 'Entry source', 'Splet': 'Web', 'Uvoz': 'Import', 'Mesečni urnik': 'Monthly schedule', 'Sistem': 'System',
  'Transakcija': 'Transaction', 'Uredi zapis': 'Edit entry', 'Dodaj nov zapis': 'Add new entry', 'Odhodek': 'Expense',
  'Prihodek': 'Income', 'Naložba': 'Investment', 'Znesek': 'Amount', 'Iz računa': 'From account', 'Na račun': 'To account',
  'Vir naložbe': 'Investment source', '+ Nov instrument': '+ New instrument', 'Ime novega instrumenta': 'New instrument name',
  'Na portfolio': 'To portfolio', 'Podrobnosti nakupa': 'Purchase details', 'neobvezno': 'optional',
  'Število enot': 'Number of units', 'Cena enote': 'Unit price', 'Provizija': 'Fee', 'Opomba': 'Note',
  'Shrani spremembe': 'Save changes', 'Dodaj transakcijo': 'Add transaction', 'Shrani': 'Save', 'Zapri': 'Close',
  'Ni nastavljeno': 'Not set', 'Ročni nakup': 'Manual purchase', 'Denarni račun': 'Cash account',
  'Neposreden priliv v': 'Direct inflow to', 'Previdni 4 %': 'Cautious 4%',
  'Srednji 7 %': 'Balanced 7%', 'Optimistični 9 %': 'Optimistic 9%', 'let': 'years',
  'Privzeta valuta': 'Default currency', 'Jezik aplikacije': 'App language',
  'Kategorija': 'Category', 'Instrument': 'Instrument',
  'Valuta je samo prikazna oznaka. Zneski se ne preračunajo.': 'Currency is a display label only. Amounts are not converted.',
  'Količina': 'Quantity', 'Zaključeno': 'Finished', 'Uredi tekoči zapis': 'Edit recurring entry', 'Uvažam …': 'Importing …',
  'Podatki instrumenta še niso dodani': 'Instrument details have not been added yet',
  'API ključ je kopiran.': 'API key copied.', 'API ključ je preklican.': 'API key revoked.',
  'API ključ je ustvarjen. Shrani ga zdaj, prikazan bo samo enkrat.': 'API key created. Save it now; it will only be shown once.',
  'Cene ni bilo mogoče izbrisati.': 'The price could not be deleted.', 'Cene ni bilo mogoče shraniti.': 'The price could not be saved.',
  'Datotek ni bilo mogoče prebrati.': 'The files could not be read.', 'Ime, uporabniško ime in začetnice so obvezni.': 'Name, username and initials are required.',
  'Instrumenta ni bilo mogoče odstraniti.': 'The instrument could not be removed.', 'Instrumenta ni bilo mogoče shraniti.': 'The instrument could not be saved.',
  'Instrumenta sta združena.': 'The instruments were merged.', 'Instrumentov ni bilo mogoče združiti.': 'The instruments could not be merged.',
  'Izberi instrument, izvorni račun in portfolio.': 'Choose an instrument, source account and portfolio.',
  'Izberi izvorni in ciljni račun.': 'Choose the source and destination accounts.', 'Izberi kategorijo in račun.': 'Choose a category and account.',
  'Izberi račun, s katerega je bila naložba plačana.': 'Choose the account used to pay for the investment.',
  'Izberi samo datoteke s končnico .csv.': 'Select only .csv files.', 'Izvorni in ciljni račun ne smeta biti enaka.': 'Source and destination accounts must differ.',
  'Kategorija s tem imenom že obstaja.': 'A category with this name already exists.',
  'Kategorije ni bilo mogoče izbrisati.': 'The category could not be deleted.', 'Kategorije ni bilo mogoče shraniti.': 'The category could not be saved.',
  'Ključa ni bilo mogoče preklicati.': 'The key could not be revoked.', 'Ključa ni bilo mogoče ustvariti.': 'The key could not be created.',
  'Ključev ni bilo mogoče naložiti.': 'Keys could not be loaded.', 'Naenkrat lahko uvoziš največ štiri CSV datoteke.': 'You can import up to four CSV files at once.',
  'Označi in ročno kopiraj ključ iz polja.': 'Select and manually copy the key from the field.',
  'Preveri začetni in končni mesec.': 'Check the start and end months.', 'Pri naložbi manjka portfelj ali instrument.': 'The investment is missing a portfolio or instrument.',
  'Pri prenosu manjka izvorni ali ciljni račun.': 'The transfer is missing a source or destination account.',
  'Profila ni bilo mogoče shraniti.': 'The profile could not be saved.', 'Račun je dodan.': 'Account added.', 'Račun je odstranjen.': 'Account removed.',
  'Račun s tem imenom že obstaja.': 'An account with this name already exists.', 'Računa ni bilo mogoče dodati.': 'The account could not be added.',
  'Računa ni bilo mogoče odstraniti.': 'The account could not be removed.',
  'Stanja ni bilo mogoče uskladiti.': 'The balance could not be reconciled.',
  'Ta zapis je že uvožen.': 'This entry has already been imported.', 'Tekočega zapisa ni bilo mogoče shraniti.': 'The recurring entry could not be saved.',
  'Tekoči zapis je dodan.': 'Recurring entry added.', 'Tekoči zapis je izbrisan.': 'Recurring entry deleted.',
  'Tekoči zapis je posodobljen.': 'Recurring entry updated.', 'Transakcije ni bilo mogoče izbrisati.': 'The transaction could not be deleted.',
  'Transakcije ni bilo mogoče shraniti.': 'The transaction could not be saved.', 'Uporabnika ni bilo mogoče ustvariti.': 'The user could not be created.',
  'Vir naložbe ni prepoznan.': 'The investment source was not recognised.', 'Zapisa ni bilo mogoče izbrisati.': 'The entry could not be deleted.',
  'Znesek mora biti večji od 0.': 'The amount must be greater than zero.',
  'Po tednih': 'By week', 'Po mesecih': 'By month',
  'Mesec transakcij': 'Transaction month', 'Gibanje cen bencina NMB 95 in dizla': 'Petrol 95 and diesel price trend',
  'Dodaj prvo ceno': 'Add the first price', 'Tvoja cena': 'Your price', 'Izbriši mojo ceno': 'Delete my price',
  'Vnesi ime računa.': 'Enter an account name.', 'Vnesi veljaven datum in stanje.': 'Enter a valid date and balance.',
  'Vnesi celo število med 1 in 31.': 'Enter a whole number between 1 and 31.',
  'Vnesi znesek najmanj 0,01 z največ dvema decimalnima mestoma.': 'Enter an amount of at least 0.01 with no more than two decimal places.',
  'Izberi datum transakcije.': 'Choose a transaction date.', 'Najmanjši znesek je 0,01.': 'The minimum amount is 0.01.', 'Vnesi ime kategorije.': 'Enter a category name.',
  'Vnesi ime zapisa.': 'Enter an entry name.',
  'Izberi instrument in portfolio.': 'Choose an instrument and portfolio.',
  'Npr. Tedenski nakup': 'E.g. weekly purchase', 'Npr. Europe ETF': 'E.g. Europe ETF',
  'Npr. naročnina za telefon': 'E.g. phone subscription',
  'Dolgovi': 'Debts', 'Zapri meni': 'Close menu', 'Povezava je prekinjena': 'Connection lost', 'Prikazani so zadnji naloženi podatki': 'Showing the last loaded data',
  'Poskusi znova': 'Try again', 'Povezava': 'Connection', 'Strežnik ni dosegljiv': 'The server is unreachable',
  'Podatkov trenutno ni mogoče naložiti. Preveri povezavo in poskusi znova.': 'The data cannot be loaded right now. Check your connection and try again.',
  'Številk ni bilo mogoče osvežiti. Prikazano obdobje:': 'The figures could not be refreshed. Period shown:',
  'Izberi drugo obdobje ali dodaj prvi zapis.': 'Choose another period or add the first entry.', 'Neveljaven datum.': 'Invalid date.',
  'Znesek ni jasen. Tisočice zapiši brez pike, npr. 1000,00.': 'The amount is ambiguous. Write thousands without a separator, e.g. 1000,00.',
  'Znesek ima lahko največ dve decimalni mesti.': 'The amount can have at most two decimal places.', 'Kategorija manjka.': 'The category is missing.',
  'Dodaj stolpec »Iz računa«: računa ni mogoče določiti samodejno.': 'Add the "Iz računa" column: the account cannot be determined automatically.',
  'Enak zapis je v datoteki že naveden.': 'The file already contains the same entry.', 'Uvoženo': 'Imported',
  'že uvoženo': 'already imported', 'zavrnjeno': 'rejected', 'Uskladi': 'Reconcile', 'Shranjujem …': 'Saving …',
  'Shrani instrument': 'Save instrument', 'brez ISIN': 'no ISIN', 'Ročno preveri te vrstice': 'Check these rows yourself', 'Uvoženo:': 'Imported:',
  'neuvoženo:': 'not imported:', 'Vrstica': 'Row', 'vrstica': 'row',
  'Uredi kategorijo': 'Edit category', 'Poljubna barva': 'Custom colour',
  'Dodaj kategorijo': 'Add category', 'Izberi račun': 'Choose an account', 'Berem datoteke …': 'Reading files …', 'Izbrane datoteke': 'Selected files',
  'Izberi ali spusti CSV datoteke': 'Choose or drop CSV files', 'Največ 4 datoteke, po ena za vsak tip transakcije.': 'Up to 4 files, one for each transaction type.',
  'Uvozi': 'Import', 'Povračilo ne sme biti večje od zneska odhodka.': 'The refund cannot be larger than the expense.',
  'Izberi račun za povračilo.': 'Choose an account for the refund.', 'Izpolni kategorijo in znesek za vsak del.': 'Fill in the category and amount of every part.',
  'Vsota razčlenjenih kategorij mora biti enaka tvojemu dejanskemu strošku.': 'The parts must add up to your actual cost.', 'Redni saving plan': 'Regular saving plan',
  'Podatki o izvoru': 'Source details', 'Drugo': 'Other',
  'Deljeni strošek': 'Shared expense',
  'Označi, če so ti drugi povrnili del plačila.': 'Select this if others paid you back part of the amount.', 'Prejeto nazaj': 'Received back',
  'Razčleni kategorije': 'Split categories',
  'Odstrani kategorijo': 'Remove category', '+ Dodaj kategorijo': '+ Add category', 'Skupaj:': 'Total:',
  'Povrnjeni del ni vključen v kategorije.': 'The refunded part is not included in the categories.', 'Prikaži vrednosti': 'Show values', 'Skrij vrednosti': 'Hide values',
  'Prihodki in odhodki po obdobjih': 'Income and expenses by period', 'Stanje računa je usklajeno.': 'The account balance has been reconciled.',
  'Kategorija je posodobljena.': 'Category updated.', 'Kategorija je dodana.': 'Category added.', 'Kategorija je izbrisana.': 'Category deleted.', 'Uredi': 'Edit',
  'Izbriši': 'Delete', 'Vnesi ime osebe.': 'Enter a person\'s name.', 'Vnesi znesek, različen od 0.': 'Enter an amount other than 0.',
  'Dolga ni bilo mogoče shraniti.': 'The debt could not be saved.', 'Zapis dolga je shranjen.': 'Debt entry saved.', 'Zapis dolga je izbrisan.': 'Debt entry deleted.',
  'Poravnave ni bilo mogoče shraniti.': 'The settlement could not be saved.', 'Dolg je poravnan.': 'Debt settled.',
  'Nov zapis': 'New entry', 'Dodaj dolg': 'Add debt', 'Oseba': 'Person', 'npr. Tine': 'e.g. Tine', '1000 ali -1000': '1000 or -1000',
  'Kaj je bilo posojeno?': 'What was lent?', 'Dodaj zapis': 'Add entry',
  'Pozitiven znesek pomeni, da ti oseba dolguje. Negativen pomeni, da dolguješ ti njej.': 'A positive amount means the person owes you. A negative one means you owe them.',
  'Stanje po osebah': 'Balance by person', 'Kdo komu dolguje': 'Who owes whom', 'dolguje tebi': 'owes you', 'dolguješ ti': 'you owe', 'poravnano': 'settled',
  'Še ni dolgov': 'No debts yet', 'Dodaj prvi zapis za osebo.': 'Add the first entry for a person.', 'Vse osebe': 'All people', 'Zgodovina': 'History',
  'Poravnaj dolg': 'Settle debt', 'Izbriši zapis': 'Delete entry', 'Še ni zapisov': 'No entries yet', 'velja od': 'valid from',
  'Cena ni veljavna. Vnesi jo npr. kot 1,439.': 'The price is not valid. Enter it as e.g. 1.439.', 'Vnesi vsaj eno veljavno ceno.': 'Enter at least one valid price.',
  'Tvoja cena goriva je shranjena.': 'Your fuel price has been saved.', 'Tvoja cena goriva je izbrisana.': 'Your fuel price has been deleted.', 'NMB 95': 'Petrol 95',
  'Dizel': 'Diesel', 'NMB 95 · €/l': 'Petrol 95 · €/l', 'Dizel · €/l': 'Diesel · €/l', 'Uradne cene': 'Official prices',
  'samodejna osvežitev z GOV.SI': 'updated automatically from GOV.SI',
  'Delno potrjena vrednost: instrumenti brez vrednosti štejejo z vloženim zneskom': 'Partly confirmed value: instruments without a value count with the invested amount',
  'Zabeleženo stanje naložbenih računov; vrednosti instrumentov še niso potrjene': 'Recorded balance of investment accounts; instrument values are not confirmed yet',
  'Instrument je shranjen.': 'Instrument saved.', 'Instrument je odstranjen.': 'Instrument removed.',
  'Za izračun potrebujemo vrednost in nakupno vrednost vseh instrumentov.': 'This needs the value and purchase cost of every instrument.',
  'Podrobnosti instrumenta': 'Instrument details', 'Tveganje': 'Risk',
  'Profil je posodobljen.': 'Profile updated.', 'Novi gesli se ne ujemata.': 'The new passwords do not match.',
  'Gesla ni bilo mogoče spremeniti.': 'The password could not be changed.',
  'Geslo je spremenjeno. Prijave na drugih napravah so končane.': 'Password changed. Other devices have been signed out.', 'Uporabnik je ustvarjen.': 'User created.',
  'Uporabnika ni bilo mogoče izbrisati.': 'The user could not be deleted.', 'Uporabnik je izbrisan.': 'User deleted.',
  'Uporabnikov ni bilo mogoče naložiti.': 'The users could not be loaded.', 'Varnost': 'Security', 'Zamenjava gesla': 'Change password',
  'Trenutno geslo': 'Current password', 'Novo geslo': 'New password', 'Ponovi novo geslo': 'Repeat the new password', 'Zamenjaj geslo': 'Change password',
  'Najmanj 10 znakov. Po zamenjavi se prijave na drugih napravah končajo.': 'At least 10 characters. Changing it signs out your other devices.', 'Uporabniki': 'Users',
  'ustvarjen': 'created', 'Ni tekočih zapisov': 'No recurring entries',
  'Dodaj ponavljajoč prihodek, odhodek ali naložbo.': 'Add a recurring income, expense or investment.', 'Dodaj tekoči zapis': 'Add recurring entry',
  'deljeno, tvoj delež': 'shared, your part', 'Uvoz ni uspel.': 'The import failed.',
  'Išči po opombi, kategoriji ali računu': 'Search by note, category or account', 'Leto transakcij': 'Transaction year', 'Vrsta transakcije': 'Transaction type',
  'ločeno od porabe': 'separate from spending', 'Prihodki − odhodki': 'Income − expenses', 'prenosi niso vključeni': 'transfers not included',
  'Še ni transakcij': 'No transactions yet', 'Dodaj prvi zapis in začni spremljati svoje finance.': 'Add the first entry and start tracking your finances.',
  'Dodaj prvo transakcijo': 'Add the first transaction', 'Strežnik ni dosegljiv. Poskusi znova.': 'The server is unreachable. Try again.',
  'Odgovora strežnika ni bilo mogoče prebrati.': 'The server response could not be read.', 'Zahteva ni uspela.': 'The request failed.',
  'Datoteke ni bilo mogoče uvoziti.': 'The file could not be imported.',
  'Spremembe so shranjene, prikaza pa ni bilo mogoče osvežiti.': 'The changes are saved, but the view could not be refreshed.',
  'Podatkov ni bilo mogoče naložiti.': 'The data could not be loaded.', 'Prijava ni uspela.': 'Sign-in failed.',
  'Strežnik ni potrdil odjave. Na skupni napravi zapri brskalnik ali poskusi znova.': 'The server did not confirm the sign-out. On a shared device, close the browser or try again.',
  'Seja je potekla. Prijavi se znova.': 'Your session has expired. Sign in again.', 'Transakcija je posodobljena.': 'Transaction updated.',
  'Vsa poraba': 'All spending', 'Mesečno povprečje': 'Monthly average', 'Poraba po mesecih': 'Spending by month', 'Odstrani izbiro': 'Remove selection',
  'Trgovine in lokali': 'Shops and venues', 'poskusno': 'trial', 'Vse ostalo': 'Everything else', 'Prepoznano po imenu v opombi': 'Found by the name in the note',
  'Tu ni zapisov z imenom trgovine ali lokala. Vpiši ga v opombo transakcije, npr. Lidl.': 'No entries here name a shop or venue. Write the name in the transaction note, e.g. Lidl.',
  'Združene opombe:': 'Joined notes:', 'Prikaži manj': 'Show less', 'del od': 'part of',
  'Za to izbiro ni odhodkov': 'No expenses for this selection',
  'Izberi drug mesec v grafu ali odstrani izbiro.': 'Choose another month in the chart or remove the selection.',
  'novo': 'new', 'Gibanje premoženja': 'Net worth over time', 'Stanje ob koncu vsakega meseca in danes': 'Balance at the end of each month and today',
  'Obdobje premoženja': 'Net worth period', 'Zadnje leto': 'Last year', 'Graf se prikaže, ko dodaš prvo transakcijo.': 'The chart appears once you add the first transaction.',
  'od konca meseca': 'since the end of', 'Gibanje premoženja po mesecih': 'Net worth by month', 'Premoženje po mesecih': 'Net worth by month',
  'Črtkani del je ocena: izračunan je iz tvojih zapisov za čas, ko stanje vseh računov še ni bilo potrjeno.': 'The dashed part is an estimate: it is worked out from your entries for the time before the balance of every account was confirmed.',
  'Premoženje': 'Net worth', 'Sprememba': 'Change', 'Izvozi': 'Export', 'Izvozi transakcije': 'Export transactions',
  'Datoteka CSV, ki jo odpre tudi Excel': 'A CSV file that also opens in Excel', 'Samo prikazane': 'Only the ones shown',
  'Zapisi, ki ustrezajo izbranim filtrom': 'Entries that match the selected filters', 'Vse transakcije': 'All transactions',
  'Celotna zgodovina, ne glede na filtre': 'The full history, regardless of filters', 'Izvoz je pripravljen.': 'The export is ready.',
  'Moj strošek': 'My cost', 'Razčlenjene kategorije': 'Split categories',
  'Transakcija je dodana.': 'Transaction added.', 'Transakcija je izbrisana.': 'Transaction deleted.',
  // Import settings and bank documents
  'Pred prvim uvozom izberi, na kateri račun se knjiži.': 'Before the first import, choose the account to book on.',
  'Prebere plačo in bančne stroške.': 'Reads the salary and bank fees.',
  'Izvirniki:': 'Originals:', 'arhiv na strežniku': 'server archive',
  'se ne shranjujejo': 'not kept', 'Nastavitve uvoza': 'Import settings',
  'OTP mesečni izpisek': 'OTP monthly statement', 'Izberi datoteko': 'Choose a file', 'Račun in izvirniki': 'Account and originals', 'Uvoz iz banke': 'Bank import',
  'Ni izbran': 'Not chosen', 'Račun izpiska': 'Statement account', 'Račun:': 'Account:',
  'Izvirni dokumenti': 'Original documents', 'Kam se shranijo': 'Where to keep them', 'Arhiv na strežniku (NAS)': 'Server archive (NAS)',
  'Ne shranjuj': 'Do not keep', 'Shrani nastavitve': 'Save settings',
  'Nastavitev uvoza ni bilo mogoče shraniti.': 'The import settings could not be saved.', 'Nastavitve uvoza so shranjene.': 'Import settings saved.',
  'Kako pripravim CSV?': 'How do I prepare a CSV?',
  'Prva vrstica so imena stolpcev, vrstni red ni pomemben. Računi in kategorije naj imajo enaka imena kot v aplikaciji.': 'The first row holds the column names, in any order. Accounts and categories need the same names as in the app.',
  'Odhodek ima negativen znesek. Če ime datoteke vsebuje »odhodki« ali »prihodki«, to velja za vse vrstice.': 'An expense has a negative amount. If the file name contains "odhodki" (expenses) or "prihodki" (income), it applies to every row.',
  'Vir je Redni saving plan, Round-up, Saveback ali Ročni nakup. Zadnji trije stolpci niso obvezni.': 'The source (Vir) is Saving plan, Round-up, Saveback or Manual. The last three columns are optional.',
  'Provizija ni jasna. Zapiši jo npr. kot 1,00.': 'The fee is ambiguous. Write it as e.g. 1,00.',
  // Short hints
  'V krajšem mesecu se zapiše zadnji dan.': 'In shorter months it is recorded on the last day.', 'Ne šteje med prihodke ali odhodke.': 'Not counted as income or an expense.',
  'Tvoj strošek:': 'Your cost:', 'Razdeli svoj strošek med več kategorij.': 'Split your cost between several categories.',
  'Ne vpliva na prihodke, odhodke in račune.': 'Does not affect income, expenses or accounts.',
  'Za izbrani datum zamenja uradno ceno. Vidna je samo tebi.': 'Replaces the official price for that date. Only you can see it.',
  'Instrumenti se prikažejo, ko dodaš prvo naložbo.': 'Instruments appear once you add the first investment.', 'Še ni naložb.': 'No investments yet.',
  'Graf se prikaže, ko dodaš prvi odhodek.': 'The chart appears once you add the first expense.',
  'Donos se izračuna, ko pri instrumentu vneseš trenutno vrednost.': 'The return is calculated once you enter the current value of the instrument.',
  'povprečje zadnjih 6 mesecev': 'average of the past 6 months',
  'Ocena pri 4 %, 7 % in 9 % letno, brez davkov. Ni napoved donosa.': 'Estimate at 4%, 7% and 9% a year, before tax. Not a return forecast.',
  'Na izbrani dan se samodejno zapišejo med transakcije.': 'Recorded automatically as transactions on the chosen day.',
  'Začne s praznim profilom v tvojem jeziku. Geslo si nato zamenja sam v svojem profilu.': 'Starts with an empty profile in your language. They can change the password in their own profile.',
  'Nastavi geslo': 'Set password', 'Začasno geslo, najmanj 10 znakov': 'At least 10 characters',
  'Novo geslo je nastavljeno. Uporabnik je odjavljen na vseh napravah.': 'The new password is set. The user is signed out on all devices.',
  'Bližnjica s ključem lahko v tvoj profil samo doda prihodek ali odhodek.': 'A shortcut with this key can only add income or expenses to your profile.',
  'Shrani ga v bližnjico, preden zapustiš to stran.': 'Save it in your shortcut before leaving this page.', 'Naslov (POST)': 'Address (POST)', 'Glava': 'Header', 'Telo JSON': 'JSON body',
  'Kategorija in račun naj imata enako ime kot v aplikaciji. Znesek je vedno pozitiven.': 'The category and account need the same name as in the app. The amount is always positive.',
}

export function t(source: string): string {
  if (language.value !== 'en') return source
  const known = english[source] ?? serverMessages[source]
  if (known) return known
  const patterns: Array<[RegExp, (...parts: string[]) => string]> = [
    [/^Skupaj na (\d+) aktivnih računih$/, (count) => `Total across ${count} active accounts`],
    [/^(\d+)\. dan$/, (day) => `Day ${day}`],
    [/^(\d+)\. teden$/, (week) => `Week ${week}`],
    [/^(\d+) % nad povprečjem prejšnjih (\d+) mesecev$/, (percent, months) => `${percent}% above the average of the previous ${months} months`],
    [/^(\d+) % pod povprečjem prejšnjih (\d+) mesecev$/, (percent, months) => `${percent}% below the average of the previous ${months} months`],
    [/^Enako kot povprečje prejšnjih (\d+) mesecev$/, (months) => `Same as the average of the previous ${months} months`],
    [/^Primerjava do (\d+)\. dne v mesecu$/, (day) => `Compared up to day ${day} of the month`],
    [/^povprečno (.+)$/, (amount) => `average ${amount}`],
    [/^Datoteka »(.+)« je izvoz iz aplikacije in ni namenjena uvozu\.$/, (name) => `"${name}" is an export from this app and is not meant for import.`],
    [/^Uskladi (.+)$/, (name) => `Reconcile ${name}`],
    [/^Začetno stanje · (.+)$/, (currency) => `Opening balance · ${currency}`],
    [/^Izberi barvo (.+)$/, (color) => `Choose colour ${color}`],
    [/^Trend prihodkov in odhodkov \((.+)\)$/, (currency) => `Income and expense trend (${currency})`],
    [/^Datoteke »(.+)« ne prepoznam kot prihodek, odhodek, naložbo ali prenos\.$/, (name) => `"${name}" was not recognised as income, expense, investment or transfer.`],
    [/^Datoteka »(.+)« ne vsebuje transakcij\.$/, (name) => `"${name}" contains no transactions.`],
    [/^Datoteka »(.+)« je iste vrste kot druga izbrana datoteka\. Za vsako vrsto izberi največ eno\.$/, (name) => `"${name}" is of the same type as another selected file. Choose at most one of each type.`],
    [/^Račun »(.+)« ne obstaja ali ni aktiven\.$/, (name) => `Account "${name}" does not exist or is not active.`],
    [/^Kategorija »(.+)« ni namenjena tej vrsti transakcije\.$/, (name) => `Category "${name}" does not belong to this transaction type.`],
    [/^Kategorija »(.+)« ne obstaja ali ni aktivna\.$/, (name) => `Category "${name}" does not exist or is not active.`],
    [/^Odstranim račun »(.+)«\? To je možno le, če še nima transakcij ali tekočih zapisov\.$/, (name) => `Remove account "${name}"? This works only if it has no transactions or recurring entries.`],
    [/^Izbrišem kategorijo »(.+)«\?$/, (name) => `Delete category "${name}"?`],
    [/^Izbrišem zapis za (.+)\?$/, (person) => `Delete the entry for ${person}?`],
    [/^Izbrišem zapis »(.+)«\?$/, (name) => `Delete entry "${name}"?`],
    [/^Označim vse dolgove z osebo (.+) kot poravnane\? Zapisi bodo izbrisani\.$/, (person) => `Mark all debts with ${person} as settled? The entries will be deleted.`],
    [/^Izbrišem tvojo ročno ceno za (.+)\?$/, (date) => `Delete your manual price for ${date}?`],
    [/^Odstranim instrument »(.+)«\?$/, (name) => `Remove instrument "${name}"?`],
    [/^Združim »(.+)« v »(.+)«\? Povezani zapisi se prenesejo na ciljni instrument\.$/, (source, target) => `Merge "${source}" into "${target}"? Linked entries move to the target instrument.`],
    [/^Izbrišem uporabnika @(.+) in vse njegove podatke\? Tega ni mogoče razveljaviti\.$/, (name) => `Delete user @${name} and all of their data? This cannot be undone.`],
    [/^Prekličem ključ »(.+)«\? Bližnjica z njim ne bo več delovala\.$/, (name) => `Revoke key "${name}"? Shortcuts using it will stop working.`],
    [/^Izbrišem tekoči zapis »(.+)«\? Že ustvarjene transakcije ostanejo v zgodovini\.$/, (name) => `Delete recurring entry "${name}"? Transactions it already created stay in the history.`],
    ...serverPatterns,
  ]
  for (const [pattern, format] of patterns) {
    const match = source.match(pattern)
    if (match) return format(...match.slice(1))
  }
  return source
}

export function setLanguage(value: string | undefined): void {
  language.value = value === 'en' ? 'en' : 'sl'
  document.documentElement.lang = language.value
}

// Existing Vue templates contain static copy across several screens and modals.
// Translate only known UI phrases; unknown text (including user data) is left as is.
export function installInterfaceTranslations(): void {
  const originalText = new WeakMap<Text, { source: string; rendered: string }>()
  const originalAttributes = new WeakMap<Element, Map<string, { source: string; rendered: string }>>()
  const translate = (value: string): string => {
    const match = /^(\s*)([\s\S]*?)(\s*)$/.exec(value)
    if (!match) return value
    return match[1] + t(match[2]) + match[3]
  }
  const update = () => {
    const root = document.body
    const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT | NodeFilter.SHOW_ELEMENT)
    let node: Node | null = walker.currentNode
    while (node) {
      if (node.nodeType === Node.TEXT_NODE) {
        const text = node as Text
        if (!text.parentElement?.closest('script, style, code, pre, option[value="__new__"]')) {
          const current = text.nodeValue ?? ''
          const previous = originalText.get(text)
          const source = previous && current === previous.rendered ? previous.source : current
          const rendered = translate(source)
          originalText.set(text, { source, rendered })
          if (current !== rendered) text.nodeValue = rendered
        }
      } else if (node instanceof Element && !node.closest('script, style, code, pre')) {
        const names = ['title', 'aria-label', 'placeholder']
        const values = originalAttributes.get(node) ?? new Map<string, { source: string; rendered: string }>()
        for (const name of names) {
          const current = node.getAttribute(name)
          if (current === null) continue
          const previous = values.get(name)
          const source = previous && current === previous.rendered ? previous.source : current
          const rendered = translate(source)
          values.set(name, { source, rendered })
          if (current !== rendered) node.setAttribute(name, rendered)
        }
        originalAttributes.set(node, values)
      }
      node = walker.nextNode()
    }
  }
  let queued = false
  const schedule = () => {
    if (queued) return
    queued = true
    queueMicrotask(() => { queued = false; update() })
  }
  const observer = new MutationObserver(schedule)
  observer.observe(document.body, { subtree: true, childList: true, characterData: true, attributes: true, attributeFilter: ['title', 'aria-label', 'placeholder'] })
  setLanguage(language.value)
  update()
  watch(language, schedule, { flush: 'post' })
}
