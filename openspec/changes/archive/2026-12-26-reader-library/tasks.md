# Tasks

## 1. The list

- [x] 1.1 Rows of the feeds are counted and left out, before the limit of links (`TestReaderFeeds`)
- [x] 1.2 A page that is an article here already is that article, however its address is written (`TestImportReader`)

## 2. The two files

- [x] 2.1 Read the CSV and the zip together, in any order; the zip alone has its own error (`TestReaderLibrary`)
- [x] 2.2 Later, memory, PDFs, EPUBs and newsletters; once each; again changes nothing (`TestImportLibrary`)
- [x] 2.3 The list first and the zip after (`TestImportLibraryListFirst`)

## 3. Where a person finds it

- [x] 3.1 The import dialog takes two files and says what goes under Later and what is left out (`Reader.test.tsx`)
- [x] 3.2 `otr import FILE FILE` (`TestCLI`)
- [x] 3.3 The guide in English and Italian, the API's description, the threat model, the changelog
