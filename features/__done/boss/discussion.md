Sometimes I say "You" or "Claude". That refers to the LLM in charge of the work.

- 1: Use sub agents to create intermediate files and save context. The interesting files are the ones created by the sub agents, which will be used in the final commit message.
-  2:Brainstorm without human = risky ; Agree . Usually, I will write a lot of context and ideas in <feature>.idea.md, so it will be important to pick in it for brainstorm, and if not, be conservative, and simple. We want to deliver fast, and not afraid to break things. So we build KISS: Keep it Stupid and Simple ; small scope and simple approach is exactly that. Note that sometimes, there will not be <feature>.idea.md, so you have less context in ROADMAP.md for that feature, and you'll have to deal with. 
- When Claude is building the brainstorm , I don't want only the decisions, I really want the questions, so that I can reply even after Claude did all the code and commit. In the workflow, there will be some time after Claude's commit to review my responses and the questions, or when I criticize the decisions Claude has taken.  
- 3: The questions queue must be more precise, with snippet of code for example, or links to the web for documentation or showing an argument. It should be a full paragraph, but not a complete article.
- 4: Claude Code will always be ran from the code project, not the global <claude-config> folder. It will have access to git. Branches must ALWAYS be starting from develop, and develop branch MUST be clean at this time.
- 5: branches merged should have commits like feat(architecture part):<feature-name> - things done, or fix(bug part):<feature-name> - things fixed, or docs: <feature-name> - documentation updated, etc. The commit message should be clear and concise, and the branch name should follow the same pattern: feat/<feature-name>, fix/<feature-name>, docs/<feature-name>, etc. this is explained in the /commit command, but this command may need to be adjusted and more precised.

Rollback   strategy: if code fails, commit as wip:<feature-name>, and explain in the commit message what is missing, and what is the next step to finish it. 
Forget about checker command, it's over-thinking. I will deprecate it
No Review batch,I will do it myself, and for this I need some time. That's why I need that workflow. I prefer you do the job, and sometimes it's bad, and I fix it. Because usually, it's a great job. 
Validation is written in the prd, and should be updated by the coding agent: tdd, coder or PBcode.
I think it's the job of boss or one of its subagent to add the depends_on filed, and organize by himself the roadmap. As it's git committed, I'm able to review it. wdyt ? Should we have another subagent ? Maybe I could sometimes use this subagent by myself.

