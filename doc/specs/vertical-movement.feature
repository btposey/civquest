Feature: Moving up and down

  @built
  Scenario: Ladders are prepared in advance
    Then each agent aims to carry 12 ladders, made from spare wood

  @built
  Scenario: Escaping a trap
    Given an agent is trapped below higher ground
    Then it climbs out with carried ladders, needing no crafting table
    And cuts steps if it has no ladders

  @partial
  Scenario: Dropping down on purpose
    Given a safe landing up to 3 blocks below, or 4 when health is good
    And enough ladders to return
    Then the agent drops down and at once hangs ladders back to where it came from
    # 4-block drops are not built. A 4-block fall costs half a heart.

  @built
  Scenario: Travel ladders stay
    Then ladders hung for travel stay in place
    But ladders used for felling are picked up

  @built
  Scenario: Working beside water and lava
    Then blocks beside water may be broken
    But blocks beside lava may not

  @built
  Scenario: Reaching air before drowning
    Given an agent under water and low on air
    Then it swims to air, going round a ceiling if need be
    And where no open water leads to air it breaks a way through, if it is allowed to
    # cq-cly

  @partial
  Scenario: Getting out of water
    Given an agent in water with air to breathe
    Then it makes for dry land and climbs onto the bank
    # cq-74k: dry land is poorly recognised underground
