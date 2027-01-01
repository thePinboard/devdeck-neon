from pathlib import Path
import json
base=Path(__file__).parent
rows=[l.strip().split('|') for l in (base/'languages.txt').read_text().splitlines() if l.strip()]
keys=rows[0][2:]
lang={};words={}
for code,name,*values in rows:
 assert len(values)==len(keys),code
 lang[code]=name;words[code]=dict(zip(keys,values))
words['en'].update(dict(line.split('|',1) for line in (base/'english.txt').read_text().splitlines() if '|' in line))
out=base/'agent/ui/i18n.js'
out.write_text('const LANGS='+json.dumps(lang,ensure_ascii=False)+', WORDS='+json.dumps(words,ensure_ascii=False)+';\n')
print(len(lang),'language options')
