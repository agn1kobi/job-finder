# Rules for this project

Build mode: Claude writes working code, and the user learns by reading and debugging it.

- Keep the code easy to read: small functions, plain names, and a comment where the reason is not obvious.
- Prefer the standard library. Add a dependency only when it saves a lot of code.
- Every feature comes with tests. Do not change a test just to make it pass. If a test is wrong, say why.
- In each pull request, say where to start reading and which command shows the change working.
- Never commit anything from `data/`: it holds the user's real applications and the Gmail sign-in.
- Tests use made-up companies and emails, never real ones.
