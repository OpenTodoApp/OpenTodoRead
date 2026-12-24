## MODIFIED Requirements

### Requirement: The statistics page

The page SHALL be at `/statistics`, reachable from Explore, in every language of the app. Each chart SHALL have a text
alternative, and its numbers SHALL be in a table on the page. On the demo it SHALL say that the reading is an example.

#### Scenario: A new server

- **WHEN** nothing was counted yet
- **THEN** the page says that the counting begins now, and shows no empty chart
