Feature: Directory discovery
  Scenario: Scan the checkout
    Given root "."
    When the roots are scanned
    Then folder "." is reported as kind "git"
    And folder "." is reported as kind "module"
    And folder "internal/fact" is reported as kind "package"
    And folder "openspec" is not reported as kind "package"
    And folder ".git" is not reported as kind "package"

  Scenario: Discover the containing repository and module from a subfolder
    Given root "internal/providers/directoryscanner"
    When the roots are scanned
    Then folder "." is reported as kind "git"
    And folder "." is reported as kind "module"
    And folder "internal/providers/directoryscanner" is reported as kind "package"
    And folder "internal/providers/directoryscanner/testdata" is reported as kind "testdata"
    And folder "internal/providers/directoryscanner/recordings" is reported as kind "recordings"

  Scenario: Assess a package on the upward path
    Given root "internal/providers/directoryscanner/testdata/features"
    When the roots are scanned
    Then folder "." is reported as kind "git"
    And folder "." is reported as kind "module"
    And folder "internal/providers/directoryscanner" is reported as kind "package"
    And folder "internal/providers/directoryscanner/testdata" is reported as kind "testdata"
    And folder "internal/providers/directoryscanner/recordings" is reported as kind "recordings"

  Scenario: Overlapping and repeated roots report each directory once
    Given root "."
    And root "internal/providers/directoryscanner"
    And root "."
    When the roots are scanned
    Then folder "." is reported once as kind "git"
    And folder "." is reported once as kind "module"
    And folder "internal/providers/directoryscanner" is reported once as kind "package"
    And folder "internal/providers/directoryscanner/testdata" is reported once as kind "testdata"
    And folder "internal/providers/directoryscanner/recordings" is reported once as kind "recordings"

  Scenario: A child root followed by a parent root reports each directory once
    Given root "internal/providers/directoryscanner"
    And root "."
    When the roots are scanned
    Then folder "." is reported once as kind "git"
    And folder "." is reported once as kind "module"
    And folder "internal/providers/directoryscanner" is reported once as kind "package"
    And folder "internal/providers/directoryscanner/testdata" is reported once as kind "testdata"
    And folder "internal/providers/directoryscanner/recordings" is reported once as kind "recordings"
    And folder "internal/fact" is reported as kind "package"

  Scenario: A missing root reports a fatal error
    Given root "nonexistent-directory-scanner-root"
    When the roots are scanned
    Then the fatal error names root "nonexistent-directory-scanner-root"
