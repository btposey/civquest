Feature: Felling trees

  @built
  Scenario: Bottom to top from underneath
    When an agent fells a tree
    Then it removes the two lowest logs from beside the trunk
    And moves underneath, looks straight up and takes the rest
    And breaks leaves only where they block the way underneath

  @built
  Scenario: Small trees first
    Given a small tree that can be removed completely from below is nearby
    Then it is chosen before a large branching tree
    And large branching trees are left standing unless wood is needed and nothing smaller will do

  @planned
  Scenario: One feller to a tree
    Given another agent is already felling a tree
    Then a second agent chooses a different one
    # cq-7rf.9
