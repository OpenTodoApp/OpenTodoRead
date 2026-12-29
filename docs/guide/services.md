# Other services

If your notes live in Notion, in Obsidian or somewhere else, what you [keep](memory.md) in Read can be there too, by itself. Keep an article, highlight a passage: a few minutes later it is there, with your notes and a link back to Read.

## Connecting one

In **Settings › Other services** choose **Connect** beside one of these. Read tries it before it saves anything, and never shows a token or a password again.

- **Notion.** Make a token of yours on [Notion’s page for tokens](https://www.notion.so/developers/tokens) with **New token**, paste it, and choose where the database goes: among your private pages, or in a page of yours. Read makes a database there, with a page for each thing you keep.
- **A folder of files.** The address of a folder on Nextcloud, ownCloud or a NAS that speaks WebDAV, with a name and a password. Each thing you keep is a Markdown file. If Obsidian opens that folder, they are notes there.
- **An address of yours.** Read sends each thing as JSON to an address you write, for a flow of n8n, Zapier or Make, or a script. Each message is signed, as [Standard Webhooks](https://www.standardwebhooks.com) do, with the key shown there.

Notion’s tokens last a year at most. When yours ends, Read says so there and asks for a new one, and what waited goes on to the same database. On Notion’s free plan only the owner of the workspace can make one. A token of an internal connection works too, once you have shared a page with it.

## What goes

Everything you keep, or, with **Only what has highlights or notes**, just that; with the article’s text or without. You can change it later. When you connect, you also say whether what you kept until now goes too.

What changes in Read, such as a new highlight or a note, reaches the page that is there. Very long texts are cut in Notion, with a link to the whole in Read.

## What you write there is yours

If you change a page or a file there, Read no longer writes over it: it only adds new highlights at its end. If you delete it, it does not come back. Taking something out of the memory, or disconnecting, deletes nothing there. Nothing comes from there into Read.

## When something goes wrong

The service says so in **Settings › Other services**, and nothing is lost: what waits goes when it can. If it does not take one thing, that one is listed with the reason, and the others go.

A server at home, such as a NAS, has an address on your own network. Read reaches those only if whoever runs the server allows it with `OTR_ALLOW_PRIVATE`.

## From elsewhere

`otr services`, the API and an agent over MCP say what went and what waits, change what goes, and send at once. Connecting is done only in the app.
