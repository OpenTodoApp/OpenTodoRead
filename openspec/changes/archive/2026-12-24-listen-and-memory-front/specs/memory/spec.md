## ADDED Requirements

### Requirement: Where the memory opens

The memory SHALL open on one field to search it, three highlights given back, one on a phone, others every day, and its categories at the
top as shelves, each with the title of what came there last and its picture when it has one, without counts. The whole list,
what has no category, the routes and the galaxy SHALL be at its end. What is written in the field SHALL be found
there, in place of the rest. A shelf SHALL open the list, named after it, from which one action leads back, and choosing the memory again SHALL open it at its first page. Something kept, or a subject to ask about,
opened from elsewhere SHALL be shown at once. The API SHALL say what came last in each category at the top.

#### Scenario: A shelf

- **WHEN** a person chooses the shelf Home
- **THEN** the list shows what is kept under Home and below it, and Back gives the first page again

#### Scenario: Searching

- **WHEN** a person writes "heat" on the first page
- **THEN** what they kept about it takes the place of the highlights and the shelves, and clearing the field gives them back

#### Scenario: Nothing kept

- **WHEN** a person who kept nothing opens the memory
- **THEN** it says how something is kept, and a web page can be kept from there
