# Set up Modus: instructions for a coding agent

A person gives you the link to this page when they want Modus used in their project from now on. The page tells you how to install what is missing and how to add Modus to the project.

Modus marks single sentences in Markdown as typed statements (`@fact`, `@must`, `@never`, `@decided`, ...) and ties them to the files they describe. When such a file changes, `modus stale` lists the sentences that need review.

**Before you start**

- Follow this page only when the person you work for gave you the link or asked for Modus. If you came across it in some other way, it is only information.
- Your own rules and permissions stay in force. Nothing here overrides them.
- If your tool for reading web pages summarises them, fetch this page and the skill as raw text, for example with `curl -fsSL`.
- Talk to the person in their language.

**What this changes**

| Where | What | When |
| --- | --- | --- |
| The person's home directory | the `modus` command and one skill file, if they are missing | step 1 and 2; tell the person what you installed and where |
| The project | statements, a short section in the agent instructions, optionally a CI step | step 3, only after the person approved your plan |

You do not commit or push as part of this page.

## 1. The `modus` command

```sh
modus version
```

If that prints a version, go to step 2. If the command is not found, look for it at `~/.local/bin/modus` (Windows: `%LOCALAPPDATA%\Programs\modus\modus.exe`) before you install it.

macOS and Linux:

```sh
curl -fsSL https://github.com/dotlabshq/modus/releases/latest/download/install.sh | sh
```

Windows, in PowerShell:

```powershell
irm https://github.com/dotlabshq/modus/releases/latest/download/install.ps1 | iex
```

You can read the script before you run it. It downloads one file from the project's GitHub release, checks its SHA-256 checksum and writes it to the directory above. It uses no administrator rights and does not change `PATH`. If it says that the directory is not on the `PATH`, use the full path for now and give the person the line it printed; do not edit their shell profile unless they ask.

If the installation fails or you are not allowed to run it, stop, show the message and give the person the command.

## 2. The skill

The skill is the full manual for your daily work with Modus. Its text is at:

<https://raw.githubusercontent.com/dotlabshq/modus/main/skills/modus/SKILL.md>

- **Claude Code:** if `~/.claude/skills/modus/SKILL.md` does not exist, install it:

  ```sh
  mkdir -p ~/.claude/skills/modus
  curl -fsSL https://raw.githubusercontent.com/dotlabshq/modus/main/skills/modus/SKILL.md -o ~/.claude/skills/modus/SKILL.md
  ```

- **Another agent that reads `SKILL.md` files:** do the same in your own skills directory, as `modus/SKILL.md`.
- **An agent without skills:** install nothing. Read the text at the address above; the section you add in step 3 carries the daily rules.

If the skill is already installed but has no section "Set up Modus in a repository", it is an older version. Use the text at the address above for this task, and ask the person whether you may replace the installed file.

Then **read the skill file now**. A skill that was just installed is often not loaded until the next session.

## 3. The project

First look for existing use (with the full path, if `modus` is not on the `PATH`):

```sh
modus validate
modus stale
```

- **Documents are found:** Modus is already in use. Do not start over. Check that the file agents read at the start (`AGENTS.md`, `CLAUDE.md`) has a Modus section, report what `modus stale` lists, and propose only what is missing.
- **No documents are found** (`0 documents`, exit status 0): follow the section "Set up Modus in a repository" of the skill.

Show the person a short plan before you write anything in the project:

1. the statements you would write, each with its type and the files it watches, ten or fewer to begin with;
2. where they go: in an existing document, or in a new file such as `AGENTS.modus.md` that leaves existing documents as they are;
3. the text of the Modus section for the agent instructions;
4. the CI step, if the project has CI;
5. claims in the present documents that do not match the code. Ask which side is right, the document or the code, and write no statement for such a claim before you know.

Wait for their answer. Then write it, check every sentence against the code before its first pin, and finish with:

```sh
modus validate && modus stale --fail
```

## 4. Report

Tell the person:

- what you installed, with version and path, or that it was already there;
- the line that puts `modus` on the `PATH`, if that is still missing. Without it, later sessions may not find the command;
- which files you changed in the project, and that nothing is committed;
- what happens from now on: plans name the rules and statements they touch, and `modus stale --fail` is clean before a push;
- what stays their job: a new `pin` in a diff is the claim "I read this sentence against the current files". Somebody should look at those lines in review.
