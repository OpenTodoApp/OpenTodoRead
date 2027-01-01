## MODIFIED Requirements

### Requirement: Where the memory opens

The memory SHALL be Kept in the library. It SHALL open on the collections by name, those inside another left to it, three
highlights given back, one on a phone, others every day, and what was kept last. The whole list
and what is in no collection SHALL be at its end. A collection SHALL open its page. Choosing the library again SHALL open it at its first page. Something kept, or a subject to ask about,
opened from elsewhere SHALL be shown at once. The API SHALL say what came last in each collection at the top.

#### Scenario: A shelf

- **WHEN** a person chooses the collection Home
- **THEN** its page shows what is in Home and below it, and Back gives the first page again

#### Scenario: Searching

- **WHEN** a person writes "heat" in the library's field
- **THEN** the articles with it and what they kept about it take the place of the rest, and clearing the field gives it back

#### Scenario: Nothing kept

- **WHEN** a person who kept nothing opens Kept
- **THEN** it says how something is kept, and a web page can be kept from there
