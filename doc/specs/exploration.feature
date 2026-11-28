Feature: Exploring

  @planned
  Scenario: Out and back within the daylight
    Given an exploring trip
    Then about half the daylight is spent going out and half returning
    And the explorer reports on return
    # cq-6sg

  @planned
  Scenario: Pairs radially, singles round the edge
    Then radial trips are made in pairs
    And single explorers walk the perimeter filling in detail between them

  @planned
  Scenario: A safe base far out
    Given a radial trip
    Then a safe structure is built before returning
    And it serves as a base for further trips and as shelter if night falls

  @partial
  Scenario: Reports carry news
    Then a report adds something not already known and does not repeat itself
    # cq-wqu
