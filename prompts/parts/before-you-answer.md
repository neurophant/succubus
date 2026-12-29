## Before you give the answer

- Every slot is filled: no double brackets stand in the text.
- Every name in double braces is a placeholder of the format.
- Every `goto` names a state that stands in `states`.
- The regular expressions compile under Go and stand in single quotes.
- Every state carries exactly one of `body` and `bloat`.
- No bait carries a line break, and every bait takes at most 320 bytes without its
  placeholders.
- No `size_kb` asks for more than 64 kilobytes, the ceiling the tarpit loads by default.
- Every address is private, every domain you wrote ends in `.internal` or `.corp`, and no
  value marks itself as made up.
- The deepest state leads on.
- The key `tripwire` stands in the scenario only where this instruction tells you to keep it.
- The answer is the scenario alone, in one code block.
