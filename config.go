package main

import "fmt"

// Kürtçe/Türkçe mesajlar

func getWelcomeMessage(firstName string) string {
	if firstName == "" {
		firstName = "Hûn"
	}

	message := `
👋 <b>Bi xêr hatî Berxwedan Bot'ê!</b>

Nav: Berxwedan Bot
📝 Deskripsiyon: Pespî daneyê û yapay zeka bot

🤖 <b>Groq AI</b> bikaranîner
⚡ Di Railway'ê de li ber xizmetê

<b>Komandên Berfireh:</b>
/destpeke - Pejirandina bota
/alîkarî - Alîkarî û komandên ku hûn dikarin bikar bînin
/ai [pirs] - Ji Groq AI'ê bipirsin

<i>Pêşwazî, %s!</i>
`
	return fmt.Sprintf(message, firstName)
}

func getHelpMessage() string {
	message := `
📋 <b>ALÎKARÎ - KOMANDÊN BOT'Ê</b>

<b>🤖 Groq AI Bot - Berxwedan</b>

<b>Komandên Berfireh:</b>

1️⃣ <b>/destpeke</b>
   Pejirandina bota û agahdarî bibînin

2️⃣ <b>/alîkarî</b>
   Ev lîsta komandan

3️⃣ <b>/ai [pirs]</b>
   Ji Groq AI'ê bipirsin
   Mînak: /ai Kurta kurê çi ye?

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

<b>💡 Mînak:</b>
/ai Tibe zanistî ya Kürtçeyê çi ye?
/ai Go programlama lîngua çi ye?
/ai Telegram API'yê çi ye?

<b>📞 Tê de pirsiyaran heye?</b>
Nave bot'ê bipirse: /ai [pirs]

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
<i>Berxwedan Bot v1.0 | Powered by Groq AI</i>
`
	return message
}

func getErrorMessage() string {
	return "❌ <b>Hêle!</b> Tiştek xelet çû. Dîsa hewl bide."
}
