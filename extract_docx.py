import re
import zipfile
import xml.etree.ElementTree as ET
from pathlib import Path

DOCS = [
    'Диплом.docx',
    'НАброски по диплому Беляев.docx',
    'Беляев М.О. отчет виртуальные СЭ.docx',
]

def extract_docx(path: Path) -> str:
    ns = {'w': 'http://schemas.openxmlformats.org/wordprocessingml/2006/main'}
    with zipfile.ZipFile(path) as z:
        data = z.read('word/document.xml')
    root = ET.fromstring(data)
    paragraphs = []
    for p in root.findall('.//w:p', ns):
        texts = []
        for t in p.findall('.//w:t', ns):
            if t.text:
                texts.append(t.text)
        if texts:
            paragraphs.append(''.join(texts))
    return '\n'.join(paragraphs)

def sanitize(name: str) -> str:
    sanitized = re.sub(r'[^a-zA-Z0-9]+', '_', name.lower()).strip('_')
    return sanitized or 'doc'

if __name__ == '__main__':
    output_dir = Path('doc_texts')
    output_dir.mkdir(exist_ok=True)
    for idx, doc in enumerate(DOCS, 1):
        path = Path(doc)
        if not path.exists():
            continue
        text = extract_docx(path)
        stem = sanitize(path.stem)
        out_path = output_dir / f"{idx:02d}_{stem}.txt"
        out_path.write_text(text, encoding='utf-8')
        print(f'Wrote {out_path}')
