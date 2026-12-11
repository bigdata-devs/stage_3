"""Builds web/demo-data.js, the offline data set of the front-end's demo mode.

It reads the expected answers of the fixed query set (corpus/expected/smoke+base.json) and the
book metadata from the local corpus mirror (corpus/mirror/<id>/pg<id>.txt), parsing the Project
Gutenberg header with the same rules as internal/indexer/metadata_parser.go.

Usage, from the repository root: python3 web/build_demo_data.py
"""

import json
import re
import sys
from pathlib import Path

REPOSITORY = Path(__file__).resolve().parent.parent
EXPECTED = REPOSITORY / "corpus" / "expected" / "smoke+base.json"
MIRROR = REPOSITORY / "corpus" / "mirror"
OUTPUT = REPOSITORY / "web" / "demo-data.js"
EXTRA_CATALOG_BOOKS = 120

LANGUAGE_CODES = {
    "afrikaans": "af", "arabic": "ar", "bulgarian": "bg", "catalan": "ca", "chinese": "zh",
    "czech": "cs", "danish": "da", "dutch": "nl", "english": "en", "esperanto": "eo",
    "finnish": "fi", "french": "fr", "galician": "gl", "german": "de", "greek": "el",
    "greek, ancient (to 1453)": "grc", "hebrew": "he", "hungarian": "hu", "icelandic": "is",
    "irish": "ga", "italian": "it", "japanese": "ja", "korean": "ko", "latin": "la",
    "middle english (1100-1500)": "enm", "norwegian": "no", "old english (ca. 450-1100)": "ang",
    "polish": "pl", "portuguese": "pt", "romanian": "ro", "russian": "ru", "serbian": "sr",
    "spanish": "es", "swedish": "sv", "tagalog": "tl", "welsh": "cy",
}
FIELD_LINE = re.compile(r"^([A-Za-z][A-Za-z ]*?):[ \t]*(.*)$")
LANGUAGE_SEPARATOR = re.compile(r"\s*,\s*|\s+and\s+|\s*;\s*")
BRACKET_SEGMENT = re.compile(r"\[[^\]]*\]")
YEAR = re.compile(r"\d{4}")


def collapse_whitespace(value):
    return " ".join(value.split())


def header_fields(header):
    fields = {}
    current = ""
    for line in header.replace("\r", "").split("\n"):
        if not line.strip():
            current = ""
        elif line[0].isspace():
            if current and fields.get(current):
                fields[current][-1] += " " + line.strip()
        else:
            match = FIELD_LINE.match(line.strip())
            current = match.group(1).strip().lower() if match else ""
            if match:
                fields.setdefault(current, []).append(match.group(2))
    return {name: [collapse_whitespace(value) for value in values] for name, values in fields.items()}


def first_year(values):
    for value in values or []:
        match = YEAR.search(BRACKET_SEGMENT.sub(" ", value))
        if match and int(match.group()):
            return int(match.group())
    return 0


def normalize_language(raw):
    cleaned = collapse_whitespace(raw).lower()
    if not cleaned:
        return "Unknown"
    if cleaned in LANGUAGE_CODES:
        return LANGUAGE_CODES[cleaned]
    codes = []
    for name in LANGUAGE_SEPARATOR.split(cleaned):
        code = LANGUAGE_CODES.get(name, name)
        if code and code not in codes:
            codes.append(code)
    return ",".join(codes)


def book_metadata(book_id):
    book_file = next((MIRROR / str(book_id)).glob("*.txt"))
    header = book_file.read_text(encoding="utf-8", errors="replace")[:20000].split("*** START")[0]
    fields = header_fields(header)
    release_year = first_year(fields.get("release date"))
    return {
        "title": next((value for value in fields.get("title", []) if value), "Unknown"),
        "author": "; ".join(fields.get("author", [])) or "Unknown",
        "language": normalize_language(", ".join(fields.get("language", []))),
        "year": first_year(fields.get("original publication")) or release_year,
    }


def main():
    expected = json.loads(EXPECTED.read_text(encoding="utf-8"))
    queries = {}
    book_ids = set(expected["books"][:EXTRA_CATALOG_BOOKS])
    for query in expected["queries"]:
        results = [result["book_id"] for result in query["results"]]
        queries[" ".join(query["terms"])] = {"total": query["total"], "results": results}
        book_ids.update(results)
    books = {}
    for book_id in sorted(book_ids):
        try:
            books[str(book_id)] = book_metadata(book_id)
        except (StopIteration, OSError) as error:
            print(f"skipping book {book_id}: {error}", file=sys.stderr)
    payload = {"source": "corpus/expected/smoke+base.json", "queries": queries, "books": books}
    OUTPUT.write_text("window.BOOGLE_DEMO_DATA = " + json.dumps(payload, ensure_ascii=False, separators=(",", ":")) + ";\n",
                      encoding="utf-8")
    print(f"{OUTPUT.relative_to(REPOSITORY)}: {len(books)} books, {len(queries)} queries")


if __name__ == "__main__":
    main()
