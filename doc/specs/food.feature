Feature: Food

  @partial
  Scenario: Foraging when hungry
    Given an agent is hungry and carries nothing to eat
    Then it looks for food

  @partial
  Scenario: Fishing nearby water
    Given water is close by and food is wanted
    Then the agent fishes, with a rod if it has one or by hand where fish are in view
    # Agents have no way to get string yet (cq-390.9).

  @planned
  Scenario: An offer of food is taken up
    When a player says food has been left for the clan
    Then an agent goes to collect it
    # cq-h9p

  @planned
  Scenario: Farming
    Given water, buckets and tilled land
    Then crops are watered, tended and harvested
