Feature: Rumors, the tavern and spare-time callings
  Recorded from code that no play ever reached, before its removal (2026-11-28); to be built
  again as agent activities.

  @planned
  Scenario: What is worth passing on
    When an agent spots a danger or a valuable deposit
    Then it records a rumor naming what and where
    And rumors are of danger, discovery, resources, trade, lore or gossip
    And a rumor can grow stale and be forgotten

  @planned
  Scenario: Rumors spread from mouth to ear
    Given two agents talking
    Then the speaker passes on rumors the listener has not heard and did not start
    And the clan knows who told whom and how far each rumor has spread

  @planned
  Scenario: Evening at the tavern
    Given the evening has come and the settlement has a tavern
    Then off-duty agents walk there and gather within a few blocks of the tavernkeeper
    And with no tavernkeeper they gather at its middle

  @planned
  Scenario: Maps are compared
    Given two agents together at the tavern
    Then each learns the places and paths the other knows

  @planned
  Scenario Outline: A calling for spare hours
    Given an agent with no spare-time calling that sees or carries <signs>
    Then it may take up <calling>

    Examples:
      | signs                                  | calling      |
      | hives, honeycomb or honey              | beekeeper    |
      | berries or sugar                       | jam maker    |
      | apples, barrels or bottles             | cider brewer |
      | candles, honeycomb or string           | chandler     |
      | mushrooms                              | mushroom grower |

  @planned
  Scenario: Temperament decides between callings
    Given more than one calling is possible
    Then a curious agent leans to bees and mushrooms
    And an industrious one to candles, jam and cider
    And the more of the makings at hand, the likelier the calling

  @planned
  Scenario: Spare hours
    Given the working day is over, or its work cannot be done
    Then an agent turns to its calling in the afternoon and to company in the evening

  @partial
  Scenario: News informs an agent's thinking
    When an agent reflects on what to do
    Then it takes the rumors the clan holds into account
    # Read when System 2 contemplates; nothing in play writes rumors yet.
