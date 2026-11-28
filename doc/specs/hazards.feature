Feature: Dangers

  @built
  Scenario: A drowned with a trident
    Given a drowned holding a trident
    Then its surroundings are treated as dangerous for a game day

  @built
  Scenario: An ordinary drowned
    Then it is simply fought and leaves no lasting mark

  @built
  Scenario: Danger shapes travel, not use
    Given a dangerous area
    Then agents do not travel into it
    But what is within reach, such as a crafting table, can still be used

  @planned
  Scenario: Powder snow
    Then agents treat powder snow as a hazard
    But an agent wearing boots crafted from rabbit leather may cross it
    # cq-7rf.1

  @planned
  Scenario: Waterfalls
    Then an agent can leave a waterfall at the top or bottom without circling
    # cq-7rf.3
