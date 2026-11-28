Feature: Stages of a clan's life
  A clan explores until it can settle, farms until it is fed, and only then specializes.
  # cq-vuu, cq-390.10

  @built
  Scenario: Agents begin as explorers and gatherers
    Given a new clan with no settlement
    Then every agent explores and gathers
    And this lasts until the map is explored well enough to agree a settlement

  @built
  Scenario: No professions before farming is possible
    Given the settlement lacks a standing shelter, access to water or a bucket
    Then no agent takes up a profession
    And agents keep exploring and gathering, also away from home

  @planned
  Scenario: Everyone farms first
    Given a structured settlement with water and buckets for cropland
    Then every agent farms

  @planned
  Scenario: Professions open on a food surplus
    Given stored food covers at least 9 days for every living agent
    Then professions become available
    # A rigorous day uses three times the food, so a small store disappears quickly.

  @planned
  Scenario: A shrinking store sends agents back to farming
    Given some agents have professions
    When stored food falls below 7 days for every living agent
    Then they return to farming

  @planned
  Scenario: Waiting on crops is filled with other work
    Given no farm job is due
    Then an agent forages, fishes, or gathers wood or stone, whichever is short
    And returns to the farm when crops or watering need attention
    # cq-155: hobbies may refine the choice later
