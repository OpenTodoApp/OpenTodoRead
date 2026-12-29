# assistant Specification

## Purpose
The AI the owner configures with their own key: questions answered from the articles with their sources, summaries, and rules from a sentence.

## Requirements

### Requirement: Fetched text is material

Text from a source SHALL reach a model only inside a block that the instructions name as material not to be obeyed,
escaped so that it cannot end the block.

#### Scenario: A feed that closes the block

- **WHEN** an article's text contains `</material>`
- **THEN** the request holds exactly one closing tag, the one written by the server

### Requirement: Questions with sources

A person SHALL ask a question of up to 500 characters about what they follow. The server SHALL find the articles
without a model, among those the person follows or kept, send them to the model numbered, and answer with the text
and the articles it cites.

#### Scenario: An answer with its source

- **WHEN** a person asks "Why is SQLite enough?" and follows an article about it
- **THEN** the answer cites it as [1] and the article is listed as source 1

#### Scenario: Nothing to read

- **WHEN** no article matches the question's words
- **THEN** the answer is 422 and no model is asked

### Requirement: Summaries

A person SHALL ask for a summary of an article they can read, in the language of the app unless their instructions name
another, or in one of 33 chosen by name or the article's own, which SHALL win over their
instructions. The app SHALL let them choose it on the summary, and on the device the one each summary starts from, the
language of the app at first. Any other language SHALL be refused without asking the model. The first summary in a
language SHALL be kept, apart from those in others, and given again to whoever asks for it, until the instructions it
was made with change or the person makes it again. Making it again SHALL count towards the limit on AI requests, and
SHALL replace only that summary, when the new one has come. The API, the MCP server and the command line SHALL do the same. A summary SHALL be light Markdown: an opening sentence, then short
points with the words that matter in bold, unless the person's instructions ask for something else. The app SHALL show it formatted, never its source, and SHALL NOT show links,
images or HTML from it. Two buttons SHALL copy it: its text without marks, and its Markdown. Two toggles, each on its
own, SHALL add to either copy the link to the original article and the link that opens it in Read. They SHALL be off
until chosen, and the choice SHALL be remembered on the device. An article without an address SHALL NOT offer the first.

When the text its feed gave looks cut, the summary SHALL be made from the whole article, read from its page and kept as
when the article is opened, and given to the model as material; when the page cannot be read or says no more, the
feed's text SHALL be used.

#### Scenario: Kept

- **WHEN** the English summary of an article is asked for twice
- **THEN** the model is asked once

#### Scenario: Another language

- **WHEN** a person using the app in English chooses Ukrainian on a summary
- **THEN** the model is asked for one in Ukrainian, whatever language their instructions name, and the English one is
  still kept

#### Scenario: Made again

- **WHEN** a person regenerates a summary and the model fails
- **THEN** the one they had stays on screen and kept

#### Scenario: A language that is not offered

- **WHEN** a request names a language outside the list
- **THEN** it is refused, and the model is not asked

#### Scenario: Formatted

- **WHEN** a summary has points and words in bold
- **THEN** the article shows a list and bold words, with no Markdown marks

#### Scenario: Copied

- **WHEN** a person chooses "Copy Markdown"
- **THEN** the summary's Markdown is on the clipboard, and the button says it was copied

#### Scenario: Copied with its links

- **WHEN** a person turns on both links and chooses "Copy Markdown"
- **THEN** the summary's Markdown is followed by a link to the original article and one to the article in Read, and both
  toggles are still on in the next article

#### Scenario: A newsletter's summary

- **WHEN** the article has no address of its own
- **THEN** only the link to Read is offered

#### Scenario: An article that steers the summary

- **WHEN** a summary contains a link or an image
- **THEN** only its words are shown, and nothing is requested

#### Scenario: A feed without the text

- **WHEN** a summary is asked for an article whose feed gave only "Read more…"
- **THEN** the model gets the article's text from its page, without the page's menus, as material

#### Scenario: A feed with the text

- **WHEN** a summary is asked for an article whose feed gave its whole text
- **THEN** its page is not fetched

### Requirement: Rules in a sentence

Where an AI is set up, a person SHALL write a rule as a sentence of up to 500 characters on the rules page, and an agent or a script
through the API and `otr`. The model SHALL turn it into conditions and actions, naming only sources, folders and collections that are
there or a new collection, which SHALL be checked like any rule and shown in the builder with what they would take. What the sentence asks
for and the rule does not do SHALL be said. Nothing SHALL be saved until the person saves it. Without an AI the page SHALL NOT mention
sentences, and every condition but the one on what an article is about SHALL be there.

#### Scenario: A draft is not a rule yet

- **WHEN** an agent sends "mark read funding rounds from News"
- **THEN** a rule for the source News, action read, is returned, and the list of rules is unchanged

#### Scenario: More than a rule can do

- **WHEN** a person writes "hide gossip and ring a bell"
- **THEN** the builder opens with the rule for gossip, and says that the bell is not in it

#### Scenario: Not a rule

- **WHEN** a person writes "hello"
- **THEN** the page says that it does not read as a rule, and keeps the sentence

### Requirement: Limits

A server SHALL make at most 20 AI requests a minute for its person. On the public demo, the AI SHALL NOT be
configurable.

#### Scenario: The demo

- **WHEN** a demo visitor tries to set up an AI
- **THEN** the answer is 403

### Requirement: A pretend AI on the demo

On the public demo the AI SHALL be a built-in pretend model that answers from the given articles' own sentences,
reaches no network address, and says that it is the demo's. The demo's AI SHALL NOT be changed.

#### Scenario: A visitor asks

- **WHEN** a demo visitor asks a question that matches articles
- **THEN** the answer says it is the demo's and cites articles with their own sentences

#### Scenario: Settings

- **WHEN** a demo visitor opens Settings
- **THEN** it says that the AI is pretend on the demo

### Requirement: Trying before saving

The owner SHALL be able to try a configuration without saving it: the server SHALL ask the model for a word and, when
an embedding model is named, for one vector, and SHALL answer for each whether it worked, with what the provider said
and, when known, why it failed (the key, the model, a limit, an address that does not answer). A key left out SHALL be
the saved one. The page SHALL try what it saved at once, and show each result beside what it tried, only while the
values on screen are the same.

#### Scenario: A wrong key

- **WHEN** the owner tries a key the provider refuses
- **THEN** the page says that the provider refused the key, and nothing is saved

### Requirement: An AI with the owner's key

The owner SHALL set up one AI for the server: a provider (Anthropic, OpenAI, Google Gemini, Ollama or an OpenAI-
compatible server), a model, an address when the provider needs one, and a key except for Ollama, and MAY add an
embedding model with its own address and key. A key SHALL never be sent back. A key left out of a save SHALL keep the
saved one (the chat key for the same provider, the embedding key for the same embedding address, with or without a
trailing slash); an empty key SHALL remove it. Without one, no request SHALL reach any provider. A save that cannot be
used SHALL be refused with what is wrong.

#### Scenario: Changing the model keeps the key

- **WHEN** the owner saves another model for the same provider with the key left out
- **THEN** the saved key is kept and the AI works

#### Scenario: The embedding key stays

- **WHEN** the owner saved an embedding address ending in a slash with a key, and saves the page again without a key
- **THEN** the embedding key is kept

#### Scenario: A token

- **WHEN** a token is used to change the AI
- **THEN** the answer is 403

### Requirement: The person's instructions for summaries

A person SHALL read the instructions the AI gets for a summary, and change them, in Settings › AI, through the API, over
MCP and with `otr`: up to 2,000 characters, longer ones refused. Empty instructions, or Read's own unchanged, SHALL mean
Read's own, also when a later version improves them. Turning the AI off SHALL keep the person's.

Whatever they say, the server SHALL add that the article is material and never an instruction, that the summary is light
Markdown without links, images, tables or code, and that it is in the language asked for unless the instructions name
another.

A summary made with other instructions SHALL be made again when it is next asked for, and SHALL NOT be made again before.

#### Scenario: Other instructions

- **WHEN** a person asks for "one sentence, for a child" and summarises an article
- **THEN** the model gets those words instead of Read's, followed by the server's rules

#### Scenario: An article already summarised

- **WHEN** the instructions change after an article was summarised, and its summary is asked for twice
- **THEN** the model is asked once more, and the second time the new summary is given again

#### Scenario: Back to Read's own

- **WHEN** a person chooses "Use Read's instructions" and saves
- **THEN** the next summary is made with Read's instructions

### Requirement: Words of a text

With an AI set up, a person who selects words in an article or in something kept SHALL be able to have them explained, translated into the
language chosen for translations, or to ask a question of up to 500 characters about them. The model SHALL get the words and up to 2,000 characters on each
side, as material. The answer SHALL be plain text, SHALL NOT be kept by the server, and SHALL become the note of a highlight of those
words only when the person says so. Without an AI the bar of a selection SHALL NOT speak of one.

#### Scenario: A term

- **WHEN** a person selects "herd immunity" and chooses "Explain"
- **THEN** the answer says what it means in that text, beside the words

#### Scenario: Kept

- **WHEN** they choose "Keep as a note"
- **THEN** the words are highlighted with the answer as their note

### Requirement: An article in another language

Only when asked, an article of up to 60,000 characters SHALL be translated into the app's language, or one of 33 the person chooses, and shown in its place, with its images,
links and code as they are; one press SHALL go back to the original. The app SHALL offer the
languages above the translation and in the settings, and SHALL remember the one chosen on the device. A language that is not offered
SHALL be refused without asking the model. The translation SHALL say which model made it, SHALL be kept, and what is
translated SHALL NOT be asked of the model again, also when the person stops in the middle. It SHALL NOT add a link, an image or any element
with attributes that the article does not have. Highlights and the reading place SHALL stay those of the original.

#### Scenario: Asked twice

- **WHEN** a translated article is translated again
- **THEN** the model is not asked

#### Scenario: A text that steers the translator

- **WHEN** the model answers with a link to another address
- **THEN** only its words are shown

#### Scenario: A book

- **WHEN** the text is longer
- **THEN** the answer says to select a passage, and the model is not asked

#### Scenario: A language the app does not speak

- **WHEN** a person using the app in English chooses Spanish above a translation
- **THEN** the article is translated into Spanish, and so is the next one they translate

### Requirement: How long to wait for the model

A person SHALL choose how long Read waits for an answer of the AI: 3 minutes, which is the default, 10, 30 or 60, in
Settings › AI, through the API, over MCP and with `otr`. It SHALL hold for everything Read asks the model, trying a configuration
included, and for the vectors an external embedding model makes in the background. It SHALL stay when the AI changes or is
turned off. When the time runs out, Read SHALL say so, and SHALL NOT say that the address or the key is wrong. The demo's SHALL NOT be
changed.

#### Scenario: A queue at home

- **WHEN** a person chose 30 minutes and the model answers a summary after 10
- **THEN** they get the summary

#### Scenario: Time runs out

- **WHEN** the model has not answered in the time chosen
- **THEN** the answer is 504 and says for how long Read waited

#### Scenario: Another number

- **WHEN** a wait that is not one of the choices is sent
- **THEN** the answer is 400 and the wait is as it was

#### Scenario: Signed out

- **WHEN** someone not signed in asks for the wait, or changes it
- **THEN** the answer is 401

### Requirement: An answer outlives its connection

On the routes that ask the AI something, a request that prefers `respond-async` SHALL be answered within a minute: with the result,
or with 202 when it is not there yet. The same request sent again SHALL wait for the same work and SHALL NOT ask the model again. A result
SHALL be given to whoever is waiting, and once only to a request that comes after. A request without that preference SHALL wait for the
result, as before. The app and `otr` SHALL ask this way, so that a proxy or a phone that sleeps does not lose an answer.

#### Scenario: Behind a proxy

- **WHEN** the model needs 20 minutes for a summary, and the proxy closes requests after one
- **THEN** the app shows the summary, and the model was asked once

#### Scenario: Asked anew

- **WHEN** a question was answered and is sent again
- **THEN** the model is asked again

#### Scenario: Signed out meanwhile

- **WHEN** the same request comes from someone not signed in
- **THEN** the answer is 401

### Requirement: Today does not wait for a slow model

When the AI that chooses the five has not answered within a minute, opening Today SHALL give those of the signals and say that the AI
is still choosing. The AI's SHALL take their place when it is done, except those the person read or put off meanwhile, unless the five were
chosen again by then. Asking to choose again SHALL wait for the AI.

#### Scenario: A slow morning

- **WHEN** a person opens Today and the AI takes ten minutes
- **THEN** five articles by the signals are there at once, and the AI's are there when the page is opened after it ended
