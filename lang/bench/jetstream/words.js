const S=["ka","ro","mi","ta","nu","shi","lo","ve","da","zu"];const word=i=>{const k=(i*7919)%3001;return S[k%10]+S[Math.floor(k/10)%10]+S[Math.floor(k/100)%10];};
const m=new Map();for(let i=0;i<400000;i++){const w=word(i);m.set(w,(m.get(w)||0)+1);}const keys=[...m.keys()].sort();let best=["",0];for(const k of keys)if(best[1]<m.get(k))best=[k,m.get(k)];
console.log(`${m.size} ${best[0]} ${best[1]} ${keys.slice(0,5).join(" ")}`);
