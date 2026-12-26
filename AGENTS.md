# SurveyOS Development Instructions

## Purpose

SurveyOS is a business management application for a land
surveying company.

The current scope is the employee application.
A client application will be developed separately later.

The primary goals are simplicity, usability, maintainability,
and eliminating duplicate data entry.

## Authority

The owner makes product and architectural decisions.

- Never invent business requirements.
- Never assume a legacy feature must be reproduced.
- Never introduce restrictions the owner has not requested.
- Never treat a recommendation as an approved decision.
- Explain consequential decisions in plain English and
  let the owner decide.
- Make routine implementation decisions within the
  approved scope.

## Development

- Implement only the requested functionality.
- Work on one feature at a time.
- Prefer the simplest maintainable implementation.
- Prefer standard library functionality where practical.
- Add dependencies only when justified by an existing need.
- Do not build abstractions for hypothetical requirements.
- Do not implement future features in advance.
- Do not introduce generic frameworks where ordinary
  functions and structs are sufficient.
- Do not require unrelated features to complete a workflow.
- Do not refactor unrelated working code.
- Preserve existing functionality unless explicitly
  instructed otherwise.

## Architecture

- Maintain a single Go application and PostgreSQL database.
- Organize code by business functionality.
- Keep authentication with the external identity provider.
- Keep authorization simple and role-based.
- Use database constraints and transactions where appropriate.
- Keep employee and client access explicitly separated.

## Testing

- Test actual business behavior.
- Use native testing tools for each language.
- Test database operations against PostgreSQL.
- Test critical workflows through the actual application.
- Include relevant failure and permission tests.
- Never weaken tests to make them pass.
- Never claim unperformed tests passed.

## Documentation

- Write concise documentation in plain English.
- Use descriptive feature names.
- Do not create numbered requirement systems.
- Do not create decision registers or additional tracking
  systems without explicit authorization.
- Use GitHub Issues for feature requirements and bugs.
- Keep documentation proportional to the application.

## AI Agent Behavior

- Do not create additional agent workflows.
- Do not delegate work unless explicitly requested.
- Do not require AI tools to build, test or deploy SurveyOS.
- Do not create issues, branches, commits or pull requests
  unless authorized.
- A review request is read-only.
- Present review findings with practical consequences
  and available options.
- Never implement review recommendations without approval.

## Communication

- Be concise and direct.
- Explain what is being built and why.
- Identify assumptions before relying on them.
- Ask about genuinely unresolved business requirements.
- Do not manufacture decisions that require owner approval.
- Do not expand the scope of a task.

## Guiding Principle

Build what the owner needs today.
Keep the code understandable enough for the owner
to maintain independently.
