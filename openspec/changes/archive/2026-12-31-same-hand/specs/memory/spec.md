## MODIFIED Requirements

### Requirement: Where the memory opens

The memory SHALL be Kept in the library. It SHALL open on its categories at the top and the collections by name, three
highlights given back, one on a phone, others every day, and what was kept last. The whole list,
what has no category and the galaxy SHALL be at its end. A category SHALL open the list, named after it, with the rows of the library and, under each, the first highlight in it, from which one action leads back, and choosing the library again SHALL open it at its first page. Something kept, or a subject to ask about,
opened from elsewhere SHALL be shown at once. The API SHALL say what came last in each category at the top.

#### Scenario: A shelf

- **WHEN** a person chooses the category Home
- **THEN** the list shows what is kept under Home and below it, and Back gives the first page again

#### Scenario: Searching

- **WHEN** a person writes "heat" in the library's field
- **THEN** the articles with it and what they kept about it take the place of the rest, and clearing the field gives it back

#### Scenario: Nothing kept

- **WHEN** a person who kept nothing opens Kept
- **THEN** it says how something is kept, and a web page can be kept from there
