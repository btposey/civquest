Feature: Building structures

  @partial
  Scenario: A level foundation comes first
    Given uneven ground where a structure will stand
    Then what stands above the floor is cleared away
    And depressions are filled upward with dirt and cobblestone until the base is flat
    And the doorway can be walked up to
    And only then is the structure built
    And no structure hangs in mid-air
    # cq-vce. Built for cabins; temporary shelters and other structures are not levelled.

  @built
  Scenario: Unsuitable ground is passed over
    Given ground too steep or deep to level, holding something built, or with nothing to fill it
    Then no floor is laid there
    And the builder chooses other ground
    # cq-vce

  @built
  Scenario: A settlement design goes up layer by layer
    Given a settlement by day and a recommended design the agent can afford
    Then the agent builds it beside home, finishing each layer before the one above
    And no quarters of a structure are parcelled out to separate builders
    # ADR-010 (quadrant building) is rejected.

  @built
  Scenario: Cabins cluster round the settlement
    Given the clan has a settlement
    Then permanent cabins stand on spaced plots around it

  @partial
  Scenario: Structures are finished
    Given a started structure
    Then its owner finishes it before starting another
    And clanmates help finish it
    # Helping is not built (cq-1b8); cabins can be left with gaps (cq-d23.2).

  @built
  Scenario: Doors and windows
    Then every cabin gets a full-height door, made from any wood
    And its windows take a glass pane, or else an upright trapdoor or a fence
    And agents never treat a window as a way through

  @built
  Scenario: Torches sit properly
    When a torch is placed on a wall
    Then it is angled from the wall and never floats

  @built
  Scenario: Workstations are reused
    Given a usable crafting table is at hand
    Then the agent uses it and does not set down another

  @planned
  Scenario: Varied designs
    Then structure designs are generated so that buildings differ
    # cq-9ff.10

  @planned
  Scenario: The player's work is respected
    Given a structure or mine made by the player
    Then agents do not damage it
    But with the player's permission they may help build or take down
    # cq-cm0
