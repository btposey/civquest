Feature: Farming roles
  Recorded from existing code (2026-11-28); to be built again as agent activities. No agent can
  reach it in play, as trades open only once farming is possible.

  @partial
  Scenario Outline: A role grows out of what an agent finds
    Given professions are open and an agent has no fixed trade
    When it has gathered or seen enough <signs>
    Then it may become a <role>
    And its manner of speech and spare-time interest change with it
    And it remembers the moment

    Examples:
      | signs                                         | role    |
      | grapes, vines or wine-making things           | vintner |
      | leads, saddles, shears, hay or herds nearby   | rancher |
      | cooking pots, stoves and cooking ingredients  | chef    |

  @partial
  Scenario: The strongest calling wins
    Then what is carried counts by its worth and amount
    And animals seen nearby count more towards ranching
    And with too little evidence the agent stays as it is

  @planned
  Scenario Outline: Knowing when a crop is ripe
    Then <crop> is harvested only when <ripe>

    Examples:
      | crop                          | ripe                    |
      | wheat, carrots and potatoes   | at its seventh stage    |
      | beetroot                      | at its third stage      |
      | modded vegetables and rice    | at its final stage      |
      | grapes                        | mature                  |
