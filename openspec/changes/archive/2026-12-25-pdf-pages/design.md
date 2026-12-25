# Design

- **PDF.js, not the browser's viewer in a frame**: phones have no viewer in a frame, and one cannot know the page or keep the look.
- **One door** (`web/src/reader/pdf.ts`), imported only when the pages are shown, so reading text costs nothing more.
- **The content security policy stays as it is**: the worker, fonts and character maps are files of Read's own server, and the
  decoders are PDF.js's JavaScript ones, because WebAssembly would need `wasm-unsafe-eval`. They are slower on JPEG 2000 and JBIG2.
- **Pictures only**: no text layer, links, forms or scripts. The text is one press away, and is where highlights live.
- **Only the pages near the screen are drawn**; the others keep their size, so the bar beside them tells the truth and a long book
  does not fill a phone's memory.
- **The service worker leaves the file alone**: a file can be 50 MB, too much to keep for every PDF opened.
- **Paper is white in dark too** (`bg-paper`): inverting would spoil figures and photographs.
