## ADDED Requirements

### Requirement: Keeping the whole article

Keeping an article whose feed cut its text SHALL keep it at once and complete the copy from the article's page soon
after, unless the person chose "never" for its source or went back to the feed's text. A copy SHALL be changed only when
every highlight is still in the new text. An article kept before SHALL be completed too, while its article is in Read.

#### Scenario: Kept from the list

- **WHEN** a person keeps a cut article without opening it
- **THEN** it is in the memory at once, and soon after with its whole text, found by the words of its page

#### Scenario: A highlight not in the page

- **WHEN** a highlight of the kept copy is not in the page's text
- **THEN** the copy and its highlight stay as they were
