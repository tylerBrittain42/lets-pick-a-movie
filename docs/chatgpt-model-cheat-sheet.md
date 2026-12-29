# ChatGPT and Codex model cheat sheet

For daily Go and DevOps work, start with **GPT-6.2 Sol at Medium**. Use **GPT-6.3 Astra at High** when a problem spans several files or systems.

## Choose a model

| Model | When to use it | Example |
|---|---|---|
| GPT-6.3 Astra | Difficult reasoning and investigation | Trace a Kubernetes failure across a deployment, service, and ingress. |
| GPT-6.2 Sol | Daily development and learning | Review Go code or work through a Terraform plan. |
| GPT-6.1 Terra | Quick writing and visual tasks | Explain a screenshot or diagram. |
| GPT-6 Luna | Small, repeatable tasks | Format a Markdown file. |

## Choose a reasoning level

| Level | When to use it |
|---|---|
| Light | Answer a short question or do a quick first review. |
| Medium | Review code, explain a concept, or plan a routine change. |
| High | Investigate a difficult bug or compare design options. |
| Extra High | Investigate a problem with several interacting causes. |
| Max | Do extensive analysis when the model offers this level. |
| Ultra | In Codex, use parallel agents for a large task when this level is available. |

## Examples for this project

| Task | Model | Reasoning |
|---|---|---|
| Understand Go syntax | Sol | Light |
| Learn Go concurrency or review a handler | Sol | Medium |
| Learn Docker, GitHub Actions, Terraform, or Kubernetes | Sol | Medium |
| Diagnose a race condition or a Kubernetes deployment failure | Astra | High |
| Investigate an incident across several systems | Astra | Extra High |
| Make a small Markdown change | Luna | High |

Model and reasoning options vary by client and plan. See the [official OpenAI model guide](https://developers.openai.com/codex/models) for current options.
