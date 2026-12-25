# Newsletters

Newsletters get lost between bills and work. Read can take them from a mailbox, the one you use or one only for Read, and show each one as a [source](sources.md), beside your sites and blogs. Your mailbox stays exactly as it is.

## Connecting your mailbox

1. In **Sources**, choose **Add a source** and then **Newsletter**.
2. Write your address. Read finds the mail server.
3. Use an **App password**, made in your mail provider’s security settings, not the password of your mail.
4. Choose the newsletters to follow. Their letters of the last 30 days arrive at once.

New ones that arrive later are proposed on the **Sources** page.

## Your addresses for Read

Give Read addresses of your own, and what is sent to them comes in by itself. Most providers deliver `name+anything@example.com` to `name@example.com`, so you can make up as many as you like: any address whose letters arrive in the mailbox works, with no filter or folder to make there.

Under **Your addresses for Read**, choose **Add an address**, write it and say what it is for:

- **Newsletter**: subscribe with it. Each newsletter becomes a source, with nothing to choose. A letter that is not a newsletter, such as the one that asks you to confirm, goes to **Later**.
- **Later**: forward any letter to it. It becomes an article to read in **Later**, and the PDF and EPUB files it brings become documents beside it.

What was sent to a new address in the last 30 days comes in at once; after that Read looks every 10 minutes. To stop a newsletter, unfollow its source: it does not come back by itself.

Whoever knows an address can send things to it. If one gets spam, remove it here and make up another.

## What Read does with your mail

- It only looks. It never writes, sends, moves or deletes anything, and does not mark messages as read.
- It knows a newsletter by its unsubscribe link or its list, and keeps nothing of your other mail, except what is sent to your addresses for Read.
- The password stays on your server, outside the database, and no API gives it back.

**Disconnect** forgets the password, the addresses and the senders. The letters already in Read stay.

## From elsewhere

`otr mail`, the API and an agent over MCP list and follow newsletters. Connecting the mailbox and changing the addresses are done only in the app.
