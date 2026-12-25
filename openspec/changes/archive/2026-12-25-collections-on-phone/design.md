# Design

- **One action**: tick where the article belongs. At 390 px the menu is in the card's sheet, with rows of 44 px; at 1280 px it is
  the same menu under the card's bar. The tick is the one of the panel an article is dragged to (`DropPanel`).
- **It stays open**, so an article goes in several collections at once. The tick is the confirmation and a second press the way
  back; taking an article out of the collection being looked at removes its card, so there the usual Undo shows.
- **A failure** takes back that one change only, closes the menu, which would cover it, and shows the message on the page.
- **Capitals** are compared in the app, where a person types a name. The store keeps names as they are.
