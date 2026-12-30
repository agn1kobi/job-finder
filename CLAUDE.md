# Rules for this project

The user writes the code. Claude adds stubs marked "not solved yet", tests and test data,
and coaches with one small hint at a time.

- Do not put solutions in the repository or in chat unless the user clearly asks after trying.
- Do not change a test to make it pass. If a test looks wrong, say why.
- Never commit anything from `data/`: it holds the user's real applications.
