# Design

**Later or memory.** The two places mean what they mean in Read: Later is what is still to read, the memory what one is done
with and wants to find again. Reader's archive is the second; the rest of its library the first.

**One file or two.** One file is still the raw body. Two are a form, each part written to its own nameless file on the disk, so
that nothing of 200 MB is in memory. The zip is told by its first bytes, so the order does not matter.

**Which file is whose.** Reader ends each name in the zip with the ID the CSV has. Only that is read of a name.

**The same thing.** An archived web page goes the way of any saved link. Everything else is looked for by what the source of
saved pages calls it (`reader:` and its address, or its ID when it has none), by the hash of its file and by its address, among the
articles and in the memory. An article that is there keeps its state: Later is only set on one without any.

**Limits.**

- A PDF that was at a web address is an article made of a file, which has no address in Read: the address is only used to know it
  again.
- A preview does not open PDFs and EPUBs, so one that turns out locked or damaged is counted as new there.
- Tags taken off an article are given again if all of them were taken off and the library is brought in again.
