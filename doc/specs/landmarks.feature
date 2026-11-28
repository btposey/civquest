Feature: Naming places
  Recorded from existing code (2026-11-28); to be built again as agent activities.

  @to-confirm
  Scenario: A place worth naming gets a name
    When an agent finds a natural feature, settlement, ruin, resource or memorial worth naming
    Then it gives it a short name (at most 24 characters) with a story behind it
    And the clan remembers the name and where it is
    # The naming exists; whether anything in play asks for it is unconfirmed.

  @to-confirm
  Scenario: A signpost marks it
    Then a signpost is set up with four short lines (at most 15 characters each)

  @planned
  Scenario: Naming without a model
    Given no language model answers
    Then the place still gets a plain name suited to its kind and clan

  @planned
  Scenario: Places are found by name and distance
    Then an agent can find the nearest known landmark, of a given kind if wanted
