from pypdf import PdfReader
import os
import json
from unstructured.partition.pdf import partition_pdf
import ollama


file_path = "/home/toor/Desktop/startSpeek/textdata/data/Touchstone-2-2nd-Edition-SB.pdf"

# with open(file_path, "rb") as file:
#     with open("output.json", "w") as output:
#         reader = PdfReader(file)
#         metadata = reader.metadata or {}
#         list_pages = []
#         for page_counter, page in enumerate(reader.pages):
#             try:
#                 page_dict = {
#                     "file_name": os.path.basename(file_path),
#                     "title": metadata.get("/Title"),
#                     "producer": metadata.get("/Producer"),
#                     "page_number": page_counter,
#                     "text": page.extract_text(),
#                 }
#             except Exception as e:
#                 print(f"Failed on page {page_counter}: {e}")
#                 continue
#             list_pages.append(page_dict)

#         output.write(json.dumps(list_pages))




#     print("Done")

reader = PdfReader(file_path)

model = "qwen2.5:3b"

results = []

for page_number, page in enumerate(reader.pages):

    print(f"Processing page {page_number + 1}/{len(reader.pages)}")

    text = page.extract_text()

    if not text:
        continue

    response = ollama.chat(
        model=model,
        messages=[
            {
                "role": "system",
                "content": """
You are an expert English teacher and educational data processor.

Your task is to analyze English learning textbook pages.

Extract:
- grammar topics
- vocabulary
- exercises
- CEFR level if possible
- lesson information
- useful metadata for a RAG system

Rules:
- Return ONLY valid JSON.
- Do not add explanations outside JSON.
- Do not invent information.
- Keep original meaning.
"""
            },
            {
                "role": "user",
                "content": text
            }
        ]
    )

    try:
        data = json.loads(response["message"]["content"])

        results.append({
            "file_name": os.path.basename(file_path),
            "page": page_number + 1,
            "original_text": text,
            "analysis": data
        })

    except Exception as e:
        print("JSON error:", e)
        print(response["message"]["content"])


with open("touchstone_processed.json", "w", encoding="utf-8") as f:
    json.dump(
        results,
        f,
        ensure_ascii=False,
        indent=2
    )

print("Done")
