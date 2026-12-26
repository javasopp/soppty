import zipfile, hashlib, os
z=zipfile.ZipFile(os.path.expandvars(r'%TEMP%\viva-5a119537\viva.zip'))
root=os.path.expandvars(r'C:\Users\Administrator\Documents\deepseek-harness\soppty\viva')
prefix=z.namelist()[0].split('/')[0]+'/'
same=diff=missing=0
diffs=[]
for name in z.namelist():
    if name.endswith('/'): continue
    rel=name[len(prefix):]
    local=os.path.join(root, rel.replace('/', os.sep))
    if not os.path.exists(local):
        missing+=1; diffs.append(('missing', rel)); continue
    data=z.read(name)
    with open(local,'rb') as f: ldata=f.read()
    if data==ldata: same+=1
    else:
        diff+=1
        if len(diffs)<10: diffs.append(('diff', rel))
print('same', same, 'diff', diff, 'missing', missing)
for d in diffs[:15]: print(d)
# local-only files
znames=set(n[len(prefix):] for n in z.namelist() if not n.endswith('/'))
extra=[]
for dp,dn,fn in os.walk(root):
    for f in fn:
        rel=os.path.relpath(os.path.join(dp,f), root).replace(os.sep,'/')
        if rel not in znames: extra.append(rel)
print('local-only', len(extra), extra[:15])
