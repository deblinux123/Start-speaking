import pdfplumber

text = ""

with pdfplumber.open("paper.pdf") as pdf:
    for page in pdf.pages:
        text += page.extract_text() or ""
        print(text)

print(text)