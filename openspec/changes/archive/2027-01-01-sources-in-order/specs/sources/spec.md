## ADDED Requirements

### Requirement: The fix of a care group

A source SHALL be in the care group noisy when the person has followed it for a week, it wrote at least 150 articles in 30 days, less than 10% of them were opened and
it has no less room in the five already; never comes before it. On the Sources page each group but loved SHALL offer what fixes all of its sources in one press: broken
ones are mended, noisy ones get less room in the five, and quiet and never ones are unfollowed once the person says so a second time.

To mend a source, Read SHALL fetch it again and, when that fails, look for its feed on its own site. A feed found on the same site that works SHALL
take the place of the old address, with everything the person had from the source; one on another site SHALL NOT. The answer SHALL say whether it works, moved, or still
does not. The same SHALL be on the API, over MCP and in `otr`.

#### Scenario: A feed that changed address

- **WHEN** a source's feed answers 404, its site names another feed, and the person mends it
- **THEN** the source is read from the new address, and its old articles, folder and weight are still there

#### Scenario: Another site

- **WHEN** the site of a broken source now leads to a different site
- **THEN** the source keeps its address and still does not work

#### Scenario: Too noisy

- **WHEN** a source wrote 300 articles in 30 days and the person opened 5
- **THEN** it is in the group noisy, and with less room in the five it is no longer

### Requirement: The order of the sources

With more than five sources, the Sources page SHALL order its list as the person chooses: by folder (at first), by how much each wrote in 30 days, by how little of it was
opened, by the longest silence, or by name.

#### Scenario: Who writes most

- **WHEN** the person orders the sources by how much they write
- **THEN** the one with the most articles in 30 days is first

### Requirement: Folders proposed for loose sources

For sources without a folder Read SHALL propose one of the person's folders when most of the articles close to theirs in meaning are in it, and nothing when no
folder stands out. The person SHALL see the proposals by folder, leave out what they do not want, and accept the rest in one press. Nothing SHALL be moved before. No text SHALL leave the
server for it, unless the owner chose an outside search model. The same SHALL be on the API, over MCP and in `otr`.

#### Scenario: A loose astronomy blog

- **WHEN** a source without a folder writes about what the sources of the folder Space write about
- **THEN** Space is proposed for it, and accepting moves it there

#### Scenario: Nothing close

- **WHEN** a source writes about what no folder has
- **THEN** no folder is proposed for it
