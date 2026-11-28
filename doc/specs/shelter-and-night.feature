Feature: Safe shelter at night

  @built
  Scenario: Refuge inside
    Given a finished cabin
    When night falls
    Then the settler goes inside, not merely to the doorway
    And rests behind a closed door until morning
    # cq-zjv

  @built
  Scenario: Doors are shut behind agents
    When an agent passes through a door
    Then the door is closed again

  @partial
  Scenario: A door left open by someone else
    Then the next agent inside closes it
    # cq-9g7

  @built
  Scenario: Openings that cannot be fitted are protected
    Given a window or doorway with nothing to fit it
    Then it is blocked with temporary blocks
    And what is temporary is known by comparing the structure with its design
    And the blocks are replaced when a fitting can be made

  @built
  Scenario: A sealed shelter is not a trap
    Given an agent behind a temporary doorway block
    Then it does not dig or climb out through the walls
    And it opens the doorway on purpose to leave

  @partial
  Scenario: Nobody is walled in or out for good
    Given the owner of a blocked shelter dies or does not return
    Then another agent can open it

  @built
  Scenario: Shelter far from home
    Given night falls far from the settlement
    Then the agent builds a small temporary shelter and leaves by its doorway
    # It needs enough blocks in hand.
