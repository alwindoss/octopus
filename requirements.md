# Octopus --- Open-Source Translation Management Platform

## 1. Product concept

The project is an open-source translation management system (TMS)
intended for both open-source and closed-source software projects.

The platform should help software teams:

-   Create projects and manage their source strings.
-   Define a primary/source language and one or more target languages.
-   Upload or create translation strings.
-   Coordinate translations from a community of contributors.
-   Track who originally translated each string and who subsequently
    edited or reviewed it.
-   Review and approve translations.
-   Recognize translators through badges, levels, achievements, and
    contribution history.
-   Allow project owners to appoint additional project managers.
-   Monitor translation progress across languages and projects.

The product should work for both public community-driven projects and
private commercial projects.

### Product vision

Build a contributor-centric translation ecosystem with transparent
attribution, practical localization workflows, and community
recognition.

### Core product principle

A translation's current value and its contribution history are different
things. The platform should preserve a permanent, auditable record of
meaningful contributions even when the current translation changes.

------------------------------------------------------------------------

## 2. Product terminology

  -----------------------------------------------------------------------
  Term                                Meaning
  ----------------------------------- -----------------------------------
  Organization                        A workspace that can contain
                                      multiple projects and members

  Project                             A software product or repository
                                      being localized

  Source language                     The language in which the original
                                      strings are maintained

  Target language                     A language into which the project
                                      is translated

  Translation key                     A stable identifier for a source
                                      string

  Source string                       The original text to be translated

  Translation                         A localized version of a source
                                      string

  Translation unit                    A source string and its
                                      language-specific translation data

  Contributor                         A person who submits or improves
                                      translations

  Reviewer                            A person authorized to review
                                      translation submissions

  Translation memory                  A store of previous translations
                                      used to suggest reusable matches

  Glossary                            A project- or organization-level
                                      collection of preferred terminology
  -----------------------------------------------------------------------

------------------------------------------------------------------------

## 3. Users, roles, and permissions

The system should support platform-level, organization-level, and
project-level permissions.

### Platform roles

-   **Platform administrator:** manages platform configuration,
    moderation, and platform-wide governance.
-   **Registered user:** can maintain a profile and participate in
    projects according to their permissions.

### Organization roles

-   **Organization owner**
-   **Organization administrator**
-   **Organization member**

An organization can contain multiple projects. Projects should also be
able to exist independently without belonging to an organization.

### Project roles

-   Project owner
-   Project manager
-   Reviewer
-   Translator
-   Viewer

A project owner should be able to appoint additional managers.
Permissions should be granular enough to support different
responsibilities, including language-specific reviewer or manager
permissions.

### Permission considerations

-   Public and private projects must have different access rules.
-   Private project content must not be exposed to unauthorized users.
-   Contribution permissions and review permissions should be
    independently configurable.
-   Projects should support open contribution, invite-only contribution,
    and open suggestions subject to review.
-   Role changes and important permission changes should be auditable.

------------------------------------------------------------------------

## 4. Functional requirements

### 4.1 Accounts and authentication

The account system should support:

-   User registration.
-   Email verification.
-   Login and logout.
-   Password reset.
-   User profile management.
-   Preferred and known languages.
-   Public contributor profiles.
-   Account deactivation and deletion.
-   Optional OAuth/social login in a later release.

### 4.2 Organizations and projects

Users should be able to:

-   Create and manage organizations.
-   Invite and remove organization members.
-   Create multiple projects within an organization.
-   Create standalone projects.
-   Configure project name, description, visibility, source language,
    and localization settings.
-   Add and remove project members.
-   Assign project roles.
-   Appoint additional project managers.
-   Configure whether the project accepts public contributions, invited
    contributors, or suggestions only.

### 4.3 Language management

Projects should support:

-   One source language.
-   Multiple target languages.
-   Regional language variants, such as language-country combinations.
-   Language-specific reviewers and managers.
-   Right-to-left languages.
-   Locale-aware pluralization rules.
-   Progress tracking independently for each target language.

### 4.4 Source-string management

Project managers and authorized users should be able to:

-   Create source strings manually.
-   Upload or import source strings in bulk.
-   Assign unique, stable translation keys.
-   Add descriptions, translator instructions, tags, and contextual
    notes.
-   Attach screenshots or other visual context.
-   Define placeholders and formatting expectations.
-   Represent plural forms and other structured string variants.
-   Revise source strings.
-   Archive obsolete strings.
-   Detect duplicate keys or likely duplicate content.
-   Identify translations that have become outdated after a source
    revision.

Source-string revisions should be retained so the system can determine
which translation was made against which version of the source.

### 4.5 Translation workspace

Translators should be able to:

-   Browse available projects and target languages.
-   Find untranslated strings.
-   Filter by status, tags, and other useful criteria.
-   Search source strings and translations.
-   Submit translations.
-   Save drafts.
-   Edit existing translations when permitted.
-   Submit alternative translations where the workflow allows them.
-   Flag uncertainty or request clarification.
-   View source descriptions, instructions, screenshots, placeholders,
    and relevant context.
-   See the status of their submissions.
-   See comments and review feedback.

The interface should make it easy to move through untranslated or
pending strings without losing context.

### 4.6 Translation status and workflow

A translation should have a clear lifecycle. A representative workflow
is:

1.  Untranslated
2.  Draft
3.  Submitted
4.  In review
5.  Changes requested
6.  Approved
7.  Outdated when the source changes

The exact workflow should be configurable by project. Some projects may
choose to accept translations without formal review; others may require
one or more approvals.

### 4.7 Attribution and contribution history

The system must preserve attribution independently of the current
translation value.

For each translation, retain information such as:

-   Original translator.
-   Latest editor.
-   Reviewer or approver.
-   Submission and modification timestamps.
-   Translation revisions.
-   Source revision to which the translation applies.
-   Review decisions and feedback.

Different kinds of contribution should be distinguishable:

-   Original translation credit.
-   Improvement or editing credit.
-   Review credit.

A permanent contribution ledger should record meaningful accepted
contributions. Updating a translation must not erase the history or
attribution of earlier contributors.

### 4.8 Review and quality assurance

Review capabilities should include:

-   Approve a translation.
-   Request changes.
-   Reject a submission with a reason.
-   Add review comments.
-   Support one or multiple approvals.
-   Support manager approval where required.
-   Optionally auto-approve contributions from trusted translators.

Automated quality checks should include:

-   Placeholder preservation.
-   Formatting-token preservation.
-   Leading/trailing whitespace checks.
-   Plural-form completeness.
-   Suspiciously identical source and target text.
-   Unusually long or short translations.
-   Duplicate or inconsistent translations.
-   Basic terminology checks against the glossary.

Quality checks should distinguish warnings from blocking errors and
should be configurable where appropriate.

### 4.9 Gamification and contributor recognition

The platform should make contributions visible and rewarding through:

-   Experience points (XP).
-   Contributor levels.
-   Badges and achievements.
-   Language-specific achievements.
-   Project milestones.
-   Contributor profiles.
-   Leaderboards.
-   Optional contribution streaks.

XP should be awarded for meaningful accepted contributions rather than
raw submission volume. The system should include anti-abuse safeguards
to discourage spam, repeated low-quality submissions, and artificial
point farming.

Possible achievement categories include:

-   First accepted translation.
-   A number of accepted translations.
-   Contributions across multiple languages.
-   Consistent reviewing.
-   High-quality contributions.
-   Completing a project or language milestone.

### 4.10 Translation memory and glossary

Translation memory should:

-   Store previously accepted translations.
-   Offer exact and fuzzy matches.
-   Show a match percentage or confidence indicator.
-   Respect project and organization permissions.
-   Avoid exposing private project content to unauthorized users.
-   Allow authorized users to reuse or adapt suggestions.

Glossary support should include:

-   Source terms.
-   Preferred translations.
-   Forbidden or discouraged translations.
-   Definitions and usage notes.
-   Project- or organization-level terminology.
-   Language-specific terminology entries.

### 4.11 Notifications

The system should support:

-   In-app notifications.
-   Email notifications.
-   Optional webhooks.
-   User notification preferences.

Events may include:

-   Invitation to an organization or project.
-   New strings requiring translation.
-   Translation submitted.
-   Review requested.
-   Changes requested.
-   Translation approved or rejected.
-   Project milestone reached.
-   Badge or level earned.

### 4.12 Dashboards and analytics

Project dashboards should show:

-   Translation progress by target language.
-   Total source strings.
-   Untranslated strings.
-   Pending submissions.
-   Approved translations.
-   Outdated translations.
-   Active translators.
-   Top contributors.
-   Recent project activity.

Organization-level and platform-level analytics can be added in later
releases.

### 4.13 Import and export

The system should plan for common localization formats, including:

-   JSON
-   PO/POT
-   XLIFF
-   CSV
-   YAML
-   Android XML
-   iOS strings and stringsdict

Import workflows should include preview and validation. Imports should
preserve existing history where possible and clearly report conflicts or
invalid records.

Exports should support:

-   All translations.
-   Selected languages.
-   Selected statuses.
-   Approved translations only.
-   Project-specific format options.

### 4.14 API and developer integrations

A developer-facing API should support operations such as:

-   Creating and managing projects.
-   Managing target languages.
-   Uploading or synchronizing source strings.
-   Retrieving translations.
-   Retrieving translation progress.
-   Exporting translations.
-   Managing API tokens.
-   Receiving webhook events.

The longer-term goal is to support localization in CI/CD workflows and
source-control integrations.

### 4.15 Community features

Potential community capabilities include:

-   Public project discovery.
-   Browsing by language or category.
-   Public contributor profiles.
-   Leaderboards.
-   Project activity feeds.
-   Translation campaigns.
-   Discussions and clarification threads.

### 4.16 Administration, security, and governance

The platform should include:

-   Platform moderation tools.
-   Audit logs.
-   Rate limiting.
-   Secure API-token management.
-   Access control checks on every relevant operation.
-   Privacy and retention controls.
-   Backup and recovery processes.
-   Safe import handling and validation.
-   Clear policies around contribution attribution and licensing.

------------------------------------------------------------------------

## 5. Release roadmap

The proposed roadmap was organized into the following releases.

  -----------------------------------------------------------------------
  Release                             Scope
  ----------------------------------- -----------------------------------
  v0.1                                Accounts, organizations, projects,
                                      languages, roles, source strings

  v0.2                                Translation editor, translation
                                      lifecycle, attribution

  v0.3                                Reviews, quality checks,
                                      notifications

  v0.4                                Badges, XP, levels, contributor
                                      profiles

  v0.5                                Import/export, translation memory

  v0.6                                API, webhooks, developer
                                      integrations

  v1.0                                Analytics, community,
                                      administration, production
                                      readiness
  -----------------------------------------------------------------------

### MVP scope

The first usable MVP should prioritize:

-   Registration and authentication.
-   User profiles.
-   Organizations and projects.
-   Multiple project managers.
-   Project roles and permissions.
-   Source and target language configuration.
-   Source-string management and revisions.
-   Translation workspace and drafts.
-   Translation attribution and history.
-   Basic review workflow.
-   Basic translation-progress dashboard.
-   In-app notifications.

The data model should account for contribution attribution and
achievements from the beginning, even if all gamification features are
not delivered in the MVP.

------------------------------------------------------------------------

## 6. Sprint plan

The proposed implementation plan consists of ten two-week sprints.
Sprint duration is a planning assumption and can be adjusted.

### Sprint 1 --- Foundation and accounts

Focus:

-   Establish application foundation.
-   Implement registration and authentication.
-   Implement email verification and password reset.
-   Create user profiles.
-   Establish initial database and testing conventions.

Expected outcome: users can register, authenticate, and manage their
basic profiles.

### Sprint 2 --- Organizations, projects, and permissions

Focus:

-   Create organizations.
-   Manage organization membership.
-   Create standalone and organization-owned projects.
-   Implement project membership.
-   Implement project roles and permissions.
-   Allow owners to appoint additional managers.
-   Implement public/private project visibility.

Expected outcome: teams can organize projects and control access.

### Sprint 3 --- Languages and source strings

Focus:

-   Configure source and target languages.
-   Support regional variants.
-   Create source strings.
-   Assign stable keys.
-   Add descriptions, instructions, tags, and context.
-   Support source revisions.
-   Support bulk source-string creation.

Expected outcome: project managers can prepare a project for
translation.

### Sprint 4 --- Translation workspace

Focus:

-   Browse translation work.
-   Find untranslated strings.
-   Filter and search.
-   Submit translations.
-   Save drafts.
-   Edit translations according to permissions.
-   Show translation status.
-   Display source context and placeholders.
-   Show language progress.

Expected outcome: translators can contribute translations in a dedicated
workspace.

### Sprint 5 --- History, attribution, and review

Focus:

-   Store translation revisions.
-   Link translations to source revisions.
-   Record original translators and later editors.
-   Record reviewer decisions.
-   Implement approval and changes-requested workflows.
-   Show contributor activity.

Expected outcome: contributions are traceable and translations can be
reviewed.

### Sprint 6 --- QA, terminology, and notifications

Focus:

-   Implement placeholder and formatting checks.
-   Add plural and whitespace checks.
-   Implement glossary support.
-   Add translation comments.
-   Implement in-app notifications.
-   Add notification preferences.

Expected outcome: translation quality and collaboration improve.

### Sprint 7 --- Gamification

Focus:

-   Add XP transactions.
-   Add contributor levels.
-   Add badges and achievements.
-   Add language-specific achievements.
-   Add leaderboards.
-   Add project milestones.
-   Implement anti-abuse safeguards.

Expected outcome: contributors receive visible recognition for
meaningful work.

### Sprint 8 --- Import/export and translation memory

Focus:

-   Implement initial localization format adapters.
-   Add import preview and validation.
-   Add export by language and status.
-   Implement translation-memory storage.
-   Add exact and fuzzy suggestions.
-   Enforce permission-aware reuse.

Expected outcome: projects can integrate with established localization
workflows.

### Sprint 9 --- API and integrations

Focus:

-   Add API tokens.
-   Expose project and language management operations.
-   Support source-string synchronization.
-   Support translation retrieval and export.
-   Add webhooks.
-   Prepare source-control and CI/CD integration patterns.

Expected outcome: development teams can automate localization workflows.

### Sprint 10 --- Analytics, community, and production readiness

Focus:

-   Add project and organization analytics.
-   Add public project discovery.
-   Add public contributor profiles and activity.
-   Add moderation tools.
-   Complete security and performance reviews.
-   Complete operational readiness, backup, and recovery work.

Expected outcome: the platform is ready for a broader release.

------------------------------------------------------------------------

## 7. User-story catalogue

The earlier requirements were organized into user stories US-001 through
US-059. The catalogue below preserves the scope and intent of those
stories in grouped form. It is not a verbatim reproduction of every
original acceptance-criteria statement.

### Accounts and profiles

-   **US-001 --- Register:** As a visitor, I can create an account so
    that I can participate in translation projects.
-   **US-002 --- Verify email:** As a registered user, I can verify my
    email address so that the platform can confirm account ownership.
-   **US-003 --- Authenticate:** As a user, I can log in and log out
    securely.
-   **US-004 --- Reset password:** As a user, I can recover access if I
    forget my password.
-   **US-005 --- Manage profile:** As a user, I can maintain my profile
    and language preferences.
-   **US-006 --- Public contributor profile:** As a contributor, I can
    display my accepted contributions and achievements.
-   **US-007 --- Deactivate or delete account:** As a user, I can
    request account deactivation or deletion subject to retention and
    attribution rules.

### Organizations, projects, and access

-   **US-008 --- Create organization:** As a user, I can create an
    organization to group related projects.
-   **US-009 --- Manage organization members:** As an organization owner
    or administrator, I can invite and manage members.
-   **US-010 --- Create project:** As an authorized user, I can create a
    project inside an organization or as a standalone project.
-   **US-011 --- Configure project:** As a project owner, I can
    configure project details and visibility.
-   **US-012 --- Manage project members:** As a project owner or
    manager, I can add and remove project members.
-   **US-013 --- Assign project roles:** As a project owner or manager,
    I can assign appropriate roles.
-   **US-014 --- Appoint additional managers:** As a project owner, I
    can appoint other users as project managers.
-   **US-015 --- Enforce membership and visibility:** As a project
    owner, I can control who can view and contribute to a project.

### Languages and source strings

-   **US-016 --- Configure languages:** As a project manager, I can set
    a source language and multiple target languages.
-   **US-017 --- Configure language-specific permissions:** As a project
    manager, I can assign reviewers or managers for particular
    languages.
-   **US-018 --- Create source string:** As an authorized user, I can
    add a source string with a stable key.
-   **US-019 --- Add source context:** As an authorized user, I can
    provide descriptions, instructions, tags, and context.
-   **US-020 --- Revise source string:** As an authorized user, I can
    update a source string while preserving its revision history.
-   **US-021 --- Bulk-create source strings:** As a project manager, I
    can upload multiple source strings.
-   **US-022 --- Organize source strings:** As a project manager, I can
    tag, filter, search, and archive strings.
-   **US-023 --- Attach visual context:** As a project manager, I can
    attach screenshots or other useful context.

### Translation workflow

-   **US-024 --- Browse translation work:** As a translator, I can
    browse strings that need translation.
-   **US-025 --- Find untranslated strings:** As a translator, I can
    focus on strings that have not yet been translated into my selected
    language.
-   **US-026 --- Search and filter:** As a translator, I can search and
    filter translation units.
-   **US-027 --- Submit translation:** As a translator, I can submit a
    translation for a target language.
-   **US-028 --- Save draft:** As a translator, I can save unfinished
    work without submitting it.
-   **US-029 --- Edit translation:** As an authorized contributor, I can
    improve an existing translation.
-   **US-030 --- View translation progress:** As a project member, I can
    see progress by language and status.
-   **US-031 --- View translation context:** As a translator, I can see
    instructions, placeholders, screenshots, and source context while
    translating.

### History, attribution, and review

-   **US-032 --- View revision history:** As an authorized user, I can
    inspect previous translation revisions.
-   **US-033 --- Preserve attribution:** As a contributor, I receive
    credit for my original translation and meaningful later
    improvements.
-   **US-034 --- Review translation:** As a reviewer, I can approve a
    translation or request changes.
-   **US-035 --- Configure approval policy:** As a project manager, I
    can configure whether translations require review and how many
    approvals are needed.
-   **US-036 --- View contributor activity:** As a project member, I can
    inspect contribution activity and review history.

### Quality, terminology, and notifications

-   **US-037 --- Validate placeholders:** As a translator or reviewer, I
    can identify missing or altered placeholders.
-   **US-038 --- Run quality checks:** As a translator or reviewer, I
    can see formatting, whitespace, pluralization, and other quality
    warnings.
-   **US-039 --- Use glossary:** As a translator, I can consult
    preferred and discouraged terminology.
-   **US-040 --- Comment on translations:** As a translator or reviewer,
    I can discuss a translation unit.
-   **US-041 --- Receive notifications:** As a user, I can receive
    relevant project and review notifications.
-   **US-042 --- Configure notification preferences:** As a user, I can
    control which notifications I receive and through which channels.

### Gamification and achievements

-   **US-043 --- Earn XP:** As a contributor, I earn experience for
    meaningful accepted contributions.
-   **US-044 --- Progress through levels:** As a contributor, I can see
    my level and progress.
-   **US-045 --- Earn badges:** As a contributor, I can earn badges for
    milestones and contribution quality.
-   **US-046 --- Earn language achievements:** As a contributor, I can
    receive recognition for work in particular languages.
-   **US-047 --- View leaderboards:** As a user, I can see contributor
    rankings where the project enables them.
-   **US-048 --- Track streaks and milestones:** As a contributor, I can
    see optional contribution streaks and project milestones.

### Import/export and translation memory

-   **US-049 --- Import localization files:** As a project manager, I
    can import supported localization files with validation and preview.
-   **US-050 --- Export translations:** As a project manager, I can
    export translations in a supported format.
-   **US-051 --- Bulk export:** As a project manager, I can export
    selected languages and statuses together.
-   **US-052 --- Use translation memory:** As a translator, I can
    receive exact and fuzzy suggestions from permitted translation
    history.

### API, integrations, analytics, and community

-   **US-053 --- Manage API tokens:** As a project manager or developer,
    I can create and revoke API tokens with appropriate permissions.
-   **US-054 --- Retrieve translations through API:** As a developer, I
    can retrieve project translations programmatically.
-   **US-055 --- Synchronize source strings through API:** As a
    developer, I can upload or update source strings programmatically.
-   **US-056 --- Receive webhooks:** As an integrator, I can receive
    events when relevant localization activity occurs.
-   **US-057 --- View analytics and reports:** As a project manager, I
    can review translation progress and contributor activity.
-   **US-058 --- Discover projects and contributors:** As a user, I can
    discover public projects and view public contributor profiles.
-   **US-059 --- Moderate and administer the platform:** As a platform
    administrator, I can manage moderation, reports, platform settings,
    and production operations.

------------------------------------------------------------------------

## 8. Cross-cutting requirements

The following concerns apply across the product:

-   Maintain audit records for important actions.
-   Enforce authorization consistently, including in API endpoints and
    background jobs.
-   Keep private project content private.
-   Use pagination for potentially large collections.
-   Provide predictable validation and error responses.
-   Confirm destructive operations.
-   Preserve translation and source history according to defined
    retention rules.
-   Handle time zones consistently.
-   Prevent concurrent edits from silently overwriting each other.
-   Make imports and exports traceable.
-   Make retryable operations safe and idempotent where appropriate.
-   Support Unicode and right-to-left languages.
-   Ensure accessibility across the application.

### Suggested non-functional targets

These were proposed as initial targets to validate and refine during
implementation:

  -----------------------------------------------------------------------
  Area                                Initial target or requirement
  ----------------------------------- -----------------------------------
  Security                            Secure authentication,
                                      authorization, secret handling, and
                                      OWASP-aligned protections

  Transport                           Encrypt network traffic in transit

  Performance                         p95 response time under 500 ms at
                                      an agreed reference load, excluding
                                      external dependencies and large
                                      file processing

  Bulk processing                     Use asynchronous processing for
                                      large imports, exports, and other
                                      long-running operations

  Scale                               Design for projects containing
                                      hundreds of thousands of strings

  Availability                        Initial hosted-service target of
                                      99.5% availability

  Accessibility                       WCAG 2.2 AA as a target

  Internationalization                Unicode, locale-aware
                                      pluralization, and RTL support

  Reliability                         Idempotent retries where
                                      appropriate

  Deployment                          Support self-hosting as well as a
                                      hosted service
  -----------------------------------------------------------------------

These figures are planning targets, not measured performance claims.

------------------------------------------------------------------------

## 9. Suggested user experience and navigation

### Main navigation

A possible top-level navigation structure:

-   Dashboard
-   Projects
-   Translate
-   Achievements
-   Community
-   Profile

### Project management areas

Project screens should provide access to:

-   Project overview.
-   Languages.
-   Source strings.
-   Translation progress.
-   Contributors and roles.
-   Review queue.
-   Glossary.
-   Translation memory.
-   Import/export.
-   API and integrations.
-   Project settings.

### Translator experience

The translator workspace should emphasize:

-   The source string and its context.
-   The target-language editor.
-   Placeholder and formatting guidance.
-   Translation-memory suggestions.
-   Glossary terms.
-   Comments and review feedback.
-   Submission status and history.

The interface should make it straightforward to translate many strings
in sequence.

------------------------------------------------------------------------

## 10. Important product decisions and design principles

1.  **Keep a permanent contribution ledger.** Do not use only the
    current translation record to represent contribution history.
2.  **Separate current translation state from historical
    contributions.** The current approved translation can change while
    earlier contributions remain attributed.
3.  **Support multiple contribution policies.** Projects may be open,
    invite-only, or open to suggestions subject to review.
4.  **Separate attribution from licensing.** Giving a contributor credit
    does not by itself settle copyright or licensing questions. The
    product should establish clear contribution and licensing policies.
5.  **Define completion consistently.** Progress should normally count
    approved translations, or the equivalent accepted state under the
    project's configured workflow.
6.  **Award XP for accepted work.** Avoid rewarding raw submission
    volume.
7.  **Build granular permissions.** Organization, project, and language
    responsibilities may differ.
8.  **Use format adapters.** Keep localization-format parsing and
    serialization separate from core translation-domain behavior.
9.  **Preserve source revision relationships.** A translation should be
    traceable to the exact source revision it addresses.
10. **Make translation-memory reuse permission-aware.** Private data
    must not leak through suggestions.

### Suggested domain concepts

The architecture should explicitly model:

-   Translation units.
-   Source revisions.
-   Translation revisions.
-   Contribution records.
-   Review decisions.
-   Organization and project memberships.
-   Achievement transactions.

These concepts should remain distinct rather than being collapsed into
one large translation table or one generic activity log.

------------------------------------------------------------------------

## 11. Example end-to-end workflow

A representative workflow for the first substantial release:

1.  A project owner creates an organization and a project.
2.  The owner appoints two additional project managers.
3.  The managers configure Hindi, German, and French as target
    languages, with English as the source language.
4.  They upload 100 English source strings.
5.  Translators discover the public project and submit translations.
6.  The platform records the original contributor for each translation.
7.  Reviewers approve translations or request changes.
8.  Contributors receive appropriate attribution for original work,
    improvements, and reviews.
9.  The project dashboard updates translation progress by language.
10. Accepted contributions can later feed achievements and translation
    memory.

------------------------------------------------------------------------

## 12. Possible future enhancements

Features considered for later releases include:

-   AI-assisted translation suggestions.
-   AI-assisted translation quality checks.
-   Community voting or alternative-translation selection.
-   Translation campaigns.
-   Translator certification or trust levels.
-   Teams within organizations.
-   GitHub and GitLab integrations.
-   Developer SDKs.
-   Mobile applications.
-   Paid organization plans.
-   Enterprise capabilities.

These should follow a stable core translation workflow rather than
delaying the first useful release.

------------------------------------------------------------------------

## 13. Success metrics

Potential product metrics include:

-   Number of active translators.
-   Number of accepted translations.
-   Translation acceptance rate.
-   Average review time.
-   Contributor retention.
-   Average translators per project.
-   Number of projects with multiple managers.
-   Translation completion by language.
-   Percentage of contributors who return and contribute again.

Metrics should be used to understand product health and improve
workflows, not to encourage low-quality contribution volume.

------------------------------------------------------------------------

## 14. Current project decisions and open questions

### Decisions made

-   **Project name:** Octopus
-   **Product category:** Open-source translation management system
-   **Intended users:** Open-source and closed-source software teams,
    translators, reviewers, and project managers
-   **Core differentiator:** Contribution attribution and translator
    recognition alongside practical translation workflows
-   **Recommended tagline:** Many languages. One community.

### Decisions still to finalize

-   Exact technology stack and deployment architecture.
-   Whether organizations are mandatory or optional for all project
    types (the proposed model supports both organization-owned and
    standalone projects).
-   Initial import/export formats for the MVP.
-   Exact translation status lifecycle.
-   Approval-policy configuration.
-   Contribution and licensing terms.
-   XP values, levels, badges, and anti-abuse rules.
-   Initial supported language catalogue and locale data source.
-   API authentication and versioning strategy.
-   Hosted-service versus self-hosted release priorities.
-   Final logo, color palette, typography, and design system.
-   Domain name, repository name, and trademark clearance.

------------------------------------------------------------------------

## 15. Recommended immediate next step

Before implementation, turn the product requirements into a detailed
engineering specification for Octopus. The specification should define
the domain model, permission matrix, translation lifecycle, contribution
ledger, API boundaries, import/export architecture, and the MVP
acceptance criteria.

A particularly important early design task is to model source revisions,
translation revisions, review decisions, and contribution records
separately. This will protect the platform's central promise:
translations can evolve without losing the history and recognition of
the people who made them possible.
