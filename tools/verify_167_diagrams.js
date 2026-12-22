#!/usr/bin/env node
'use strict';

// Verify the production diagram/export functions using saved API responses.
// No production hooks or browser framework are required. DOM boot is excluded
// in this isolated VM; only the download and toast transports are captured.
// Usage: node tools/verify_167_diagrams.js --fixtures DIR --output DIR
// Optional PNG rendering uses an already installed sharp package.
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');
const assert = require('node:assert/strict');
const crypto = require('node:crypto');

function argument(name) {
  const index = process.argv.indexOf(name);
  return index < 0 ? null : process.argv[index + 1];
}
if (process.argv.includes('--help') || !argument('--fixtures') || !argument('--output')) {
  console.log('Usage: node tools/verify_167_diagrams.js --fixtures DIR --output DIR');
  process.exit(process.argv.includes('--help') ? 0 : 2);
}
const fixtureDir = path.resolve(argument('--fixtures'));
const outputDir = path.resolve(argument('--output'));
const sourcePath = path.resolve(__dirname, '../web/app.js');
const source = fs.readFileSync(sourcePath, 'utf8');
const boot = "\n  document.querySelector('.tabbar').addEventListener";
const cut = source.indexOf(boot);
assert(cut > 0 && source.indexOf(boot, cut + 1) === -1, 'Expected one DOM boot boundary');
const captures = [];
const context = vm.createContext({captures});
vm.runInContext(source.slice(0, cut) + `
  download = (name, content, type) => captures.push({name,content,type});
  toast = () => {};
  globalThis.diagramTest = {buildDiagramSVG, renderDiagram, exportDiagram, diagramDescription, state};
})();`, context, {filename: sourcePath, timeout: 5000});
const api = context.diagramTest;
api.state.ready = true;

const decodeXML = text => text.replace(/&(lt|gt|amp|quot|apos|#39);/g, (_, entity) => ({lt:'<',gt:'>',amp:'&',quot:'"',apos:"'",'#39':"'"}[entity]));
function attributes(text) {
  return Object.fromEntries([...text.matchAll(/([\w:-]+)="([^"]*)"/g)].map(m => [m[1],decodeXML(m[2])]));
}
function numeric(attrs, name) {
  const value = Number(attrs[name]);
  assert(Number.isFinite(value), `Invalid ${name}`);
  return value;
}
function svgGeometry(svg) {
  const root = attributes(svg.match(/^<svg\b([^>]*)>/)[1]);
  const width = numeric(root,'width'), height = numeric(root,'height');
  assert(width > 0 && height > 0);
  assert.deepEqual(root.viewBox.split(' ').map(Number),[0,0,width,height]);
  const boxes = [...svg.matchAll(/<g>(.*?)<\/g>/gs)].map(match => {
    const body = match[1];
    const rect = attributes(body.match(/<rect\b([^>]*)\/>/)[1]);
    const x = numeric(rect,'x'), y = numeric(rect,'y'), w = numeric(rect,'width'), h = numeric(rect,'height');
    assert(w > 0 && h > 0 && x > 0 && y > 0 && x+w < width && y+h < height, 'Box outside SVG');
    const texts = [...body.matchAll(/<text\b([^>]*)>(.*?)<\/text>/gs)].map(m => ({...attributes(m[1]),value:decodeXML(m[2])}));
    let previous = null;
    for (const text of texts) {
      const tx = numeric(text,'x'), ty = numeric(text,'y'), size = numeric(text,'font-size');
      assert(tx > x && tx < x+w, 'Text anchor outside its box');
      assert(ty-size > y && ty+size*.22 < y+h, 'Text line clipped vertically');
      if (text.textLength != null) assert(numeric(text,'textLength') <= w-20, 'Fitted text exceeds box width');
      if (previous) assert(ty-previous.y >= size*.8 + previous.size*.2, 'Adjacent text lines overlap');
      previous = {y:ty,size};
    }
    return {x,y,width:w,height:h,fill:rect.fill,texts};
  });
  assert(boxes.length, 'Expected diagram boxes');
  for (let i=1;i<boxes.length;i++) assert(boxes[i].x > boxes[i-1].x+boxes[i-1].width+2.5, 'Diagram boxes overlap');
  for (const match of svg.matchAll(/<path d="M ([\d.]+) ([\d.]+) v 17 H ([\d.]+) v -17"/g)) {
    const left=Number(match[1]), y=Number(match[2]), right=Number(match[3]);
    assert(left >= 0 && right <= width && right > left);
    assert(y > Math.max(...boxes.map(b=>b.y+b.height)) && y+17 < height, 'Bracket overlaps boxes or SVG boundary');
  }
  return {width,height,boxes};
}

const words = new Map();
function collect(value) {
  if (!value || typeof value !== 'object') return;
  if (value.diagram && Array.isArray(value.diagram.slots) && value.transliteration) words.set(value.transliteration,value);
  if (Array.isArray(value)) value.forEach(collect);
  else for (const [key,child] of Object.entries(value)) {
    if (['words','word','result','response','results','candidate','current','cases'].includes(key)) collect(child);
  }
}
for (const filename of fs.readdirSync(fixtureDir).filter(x=>x.endsWith('.json'))) collect(JSON.parse(fs.readFileSync(path.join(fixtureDir,filename),'utf8')));
assert(words.size,'No API word fixtures found');
fs.mkdirSync(outputDir,{recursive:true});
const cases=[];
function verifyCase(name,diagram,term,insertedPosition=0) {
  const before=JSON.stringify(diagram);
  const html=api.renderDiagram(diagram,term,name,insertedPosition);
  const shown=html.match(/<svg\b[\s\S]*?<\/svg>/)?.[0];
  assert(shown,'Rendered diagram absent');
  assert.equal(JSON.stringify(diagram),before,'Renderer mutated the API diagram');
  api.exportDiagram(name);
  const download=captures.pop();
  assert(download && download.type === 'image/svg+xml;charset=utf-8','Wrong export type');
  assert.equal(download.content,'<?xml version="1.0" encoding="UTF-8"?>\n'+shown,'Export differs from displayed SVG');
  assert.equal(api.state.diagramExports.get(name).svg,shown,'Cached SVG differs from display');
  assert(!shown.includes('undefined') && !shown.includes('NaN'),'Unresolved SVG value');
  const geometry=svgGeometry(shown);
  assert.equal(geometry.boxes.length,diagram.slots.length);
  const visibleTexts=[...shown.matchAll(/<text\b([^>]*)>(.*?)<\/text>/gs)].map(m=>({...attributes(m[1]),value:decodeXML(m[2])}));
  const finalOmegaCaptions=visibleTexts.filter(t=>t.value==='ωι: word-final only; Y = ∅.');
  assert.equal(finalOmegaCaptions.length,diagram.slots.some(s=>s.greek?.includes('ωι'))?1:0,'Word-final omega-i condition must be visible SVG text exactly when applicable');
  for (const text of finalOmegaCaptions) {
    const y=numeric(text,'y'),size=numeric(text,'font-size');
    assert(y-size>Math.max(...geometry.boxes.map(b=>b.y+b.height)),'Omega-i caption overlaps the boxes');
    assert(y+size*.22<geometry.height,'Omega-i caption is clipped');
  }
  const description=decodeXML(shown.match(/<desc[^>]*>([\s\S]*?)<\/desc>/)[1]);
  diagram.slots.forEach((slot,index)=>{
    if (slot.greek?.length) {
      assert(description.includes('Greek: '+slot.greek.join(', ')),'Accessible description lost Greek equivalents');
      assert(geometry.boxes[index].texts.some(t=>t.value==='Greek'),'Greek row label absent');
      assert(html.includes('diagram-slot-greek'),'HTML text alternative lost Greek');
    }
  });
  if (insertedPosition) {
    const group=diagram.groups[insertedPosition-1];
    assert(group,'Missing selected insertion group');
    const ordinary=svgGeometry(api.buildDiagramSVG(diagram,term,name+'-ordinary'));
    geometry.boxes.forEach((box,index)=>assert.equal(box.fill!==ordinary.boxes[index].fill,index>=group.start&&index<=group.end,'Insertion highlighting leaked outside the selected sign'));
    assert(shown.includes('>+ '+group.label+'</text>'),'Inserted sign bracket lacks + label');
    assert(description.includes('hypothetically inserted sign at position '+insertedPosition));
  }
  fs.writeFileSync(path.join(outputDir,name+'.svg'),download.content);
  fs.writeFileSync(path.join(outputDir,name+'.html'),html);
  const result={name,term,insertedPosition,width:geometry.width,height:geometry.height,slots:geometry.boxes.length,greekRows:diagram.slots.filter(s=>s.greek?.length).length,svgSHA256:crypto.createHash('sha256').update(download.content).digest('hex')};
  cases.push(result);
  return {description,shown,geometry};
}

const requested=['pa-ta','ko-ro','a-na-ka','i-ja','a-ja','a-ko-ro','o','po','qa','qe','qo'];
for (const term of requested) {
  const word=words.get(term);
  if (word) verifyCase(term,word.diagram,term);
}
for (const term of ['pa-ta','ko-ro','o','po','qo']) assert(cases.some(x=>x.term===term),'Required fixture missing: '+term);
const koRo=words.get('ko-ro').diagram;
const oSlots=koRo.slots.filter(s=>s.kind==='vowel'&&s.label==='O');
assert.equal(oSlots.length,2);
assert(!oSlots[0].greek.includes('ωι') && oSlots[1].greek.includes('ωι'),'Final-only omega-i metadata was not preserved');
assert(oSlots[1].note.includes('Y = ∅')&&oSlots[1].note.includes('ῳ'),'Final omega-i condition absent');

let insertion=[...words.values()].find(word=>Array.isArray(word.insertionPositions)&&word.insertionPositions.length===1&&['a-ko','a-mo-ta'].includes(word.transliteration))||null;
for (const word of words.values()) {
	if (insertion) break;
  const completion=word.recovery?.completions?.find(c=>['a-ko','a-mo-ta'].includes(c.transliteration));
  if (completion) {insertion=completion;break;}
}
assert(insertion,'A known-position recovery API fixture is required');
verifyCase('inserted-sign',insertion.diagram,insertion.transliteration,insertion.insertionPositions[0]);

// This synthetic rendering probe extends real metadata only to test wrapping
// and escaping. It is not a new phonetic rule or dictionary attestation.
const stress=JSON.parse(JSON.stringify(words.get('o').diagram));
stress.slots[0].greek=['κκ','ττ','μμ','νν','ππ','λλ','ρρ','σσ','ωι','κ','γ','χ','τ','δ','θ','π','β','φ'];
stress.slots[0].note='Test note <tag> & "quote"';
const escaped=verifyCase('wrapping-and-escaping',stress,'o <tag> & "quote"');
assert(!escaped.shown.includes('<tag>'),'Unescaped XML markup');
assert(escaped.shown.includes('&lt;tag&gt;')&&escaped.description.includes('Test note <tag> & "quote"'));
assert(escaped.geometry.boxes[0].texts.filter(t=>t['font-size']==='20').length>1,'Greek wrapping probe did not exercise several lines');

async function main() {
  let sharp;
  try {sharp=require('sharp');} catch {}
  if (sharp) {
    for (const item of cases) {
      await sharp(Buffer.from(fs.readFileSync(path.join(outputDir,item.name+'.svg')))).png().toFile(path.join(outputDir,item.name+'.png'));
      item.pngRendered=true;
    }
  }
  const report={version:'1.6.7',sourceSHA256:crypto.createHash('sha256').update(source).digest('hex'),status:'passed',apiFixtureCount:words.size,cases,checks:['displayed SVG equals exported SVG','Greek rows in SVG and accessible text','box and text-line geometry','final omega-i metadata and condition','word-final omega-i condition is visible text in SVG export','missing-sign highlight scope','XML escaping and long Greek rows'],pngRendering:sharp?'sharp':'unavailable'};
  fs.writeFileSync(path.join(outputDir,'verification.json'),JSON.stringify(report,null,2)+'\n');
  console.log(JSON.stringify({status:report.status,cases:cases.length,rendered:cases.filter(c=>c.pngRendered).length,report:path.join(outputDir,'verification.json')}));
}
main().catch(error=>{console.error(error.stack);process.exitCode=1;});
