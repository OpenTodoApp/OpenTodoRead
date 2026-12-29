# Design

## The route

`POST /api/v1/memory/import/parts` takes the bytes of one part. Without `upload` it starts a file; with `upload` and `at` it adds to
it. It answers `{upload, size}`, where `size` is how much is there. Then `POST /api/v1/memory/import?uploads=A,B`, or its preview, reads
those files in place of a body.

- A part is read whole, 16 MB at most, before any of it is written: one that is cut leaves nothing.
- A part the server has already, as its answer was lost, changes nothing, and `size` says where to go on. One that would leave a
  hole is refused (409 `upload_at`).
- The files are in the data folder without a name, as those sent whole are, so a restart leaves nothing behind. One goes once it was
  brought in, or after an hour unused; the oldest goes when there would be more than three. An unknown one is 404 `upload_gone`, and the
  app sends the file again by itself.

## How large a part is

8 MB, halved each time one does not arrive, down to 512 KB: under the limit of Cloudflare at once, and of an Nginx nobody set up
after a few tries. No limit is asked of the person or guessed from who the proxy is.

A 413 is tried again at once with less. No answer, or a 5xx, is tried again after a pause. Six failures in a row end it.

## Long work

Thousands of articles may take a small server longer than a proxy waits for an answer (100 s for Cloudflare). A file sent in parts is
brought in as an answer of the AI is (`patient.go`): 202 while it works, and the same request again waits for the same work. A file in
the request itself is not, as its body would be held in memory.

## Others considered

- **Tell the person to change the proxy, or go around it.** Most cannot, or do not know there is one.
- **Read the zip in the browser and send only what is needed.** Less to send, but the limits and checks of the server would have to
  be written twice, and one large PDF would still not pass.
- **A resumable upload protocol (tus).** A dependency on both sides, for one route.

## The dialog

Its main action stays **Bring them in**. While a file of more than one part goes, "Sending the file…" has a bar under it with how much has
gone, the one of Settings › Search. The same at 390 and 1280 px.
