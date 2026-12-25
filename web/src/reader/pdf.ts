import { getDocument, GlobalWorkerOptions, type PDFDocumentLoadingTask } from 'pdfjs-dist/legacy/build/pdf.mjs'
import worker from 'pdfjs-dist/legacy/build/pdf.worker.min.mjs?url'

// PDF.js (Apache-2.0) draws the pages of a PDF. This file is its only door, imported when pages are first shown, so
// who never opens them never downloads it. The build is the one for browsers of the last few years, not only this one's.
GlobalWorkerOptions.workerSrc = worker

/** Where vite.config.ts puts the character maps, fonts and image decoders that PDF.js asks for by name. */
const files = `${import.meta.env.BASE_URL}${__PDFJS_FILES__}/`

/** Opens a PDF of this server. destroy() on what it gives ends its requests and its worker. */
export const openPDF = (url: string): PDFDocumentLoadingTask =>
  getDocument({
    url,
    cMapUrl: `${files}cmaps/`,
    standardFontDataUrl: `${files}standard_fonts/`,
    wasmUrl: `${files}wasm/`,
    // The security policy runs no WebAssembly: the same decoders in JavaScript do.
    useWasm: false,
  })
