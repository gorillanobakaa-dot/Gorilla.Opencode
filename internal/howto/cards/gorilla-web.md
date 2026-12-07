# gorilla-web (embedded toolbox)

Reads web pages as text, searches the web and downloads files. The web_fetch and web_search tools run it: use them, and this only for what they cannot do.

    gorilla-web fetch URL --max-tokens 4000        # clean text of one page; --links adds the addresses
    gorilla-web more CURSOR                        # the rest of a long page, from the "next:" line, without a download
    gorilla-web search WORDS --limit 5             # results; "weather in London now" gives the numbers
    gorilla-web download URL --output f.zip        # save a file and print its SHA-256; never overwrites
    gorilla-web open                               # a text browser for a person at a terminal; you cannot use it
    gorilla-web --version

CAPTCHA_REQUIRED and RATE_LIMITED mean that the engine refused, not that nothing exists.
