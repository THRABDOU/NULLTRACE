import { save } from "./model";

// Serialize only React-rendered report content. Preserve escaped text and drop
// interactive controls. No operator-supplied markup, external assets or scripts.
export function downloadDocument(content: HTMLElement, filename: string) {
  const root = content.cloneNode(true) as HTMLElement;
  root
    .querySelectorAll("button,form,input,select,script,style,link,iframe,svg")
    .forEach((el) => el.remove());
  root.querySelectorAll("details").forEach((el) => (el.open = true));
  const html =
    `<!doctype html><html lang="en"><head><meta charset="utf-8">
 <meta http-equiv="Content-Security-Policy" content="default-src 'none';style-src 'unsafe-inline';base-uri 'none';form-action 'none'">
 <meta name="viewport" content="width=device-width,initial-scale=1"><title>NULLTRACE · Engineering report</title>
 <style>
 body{max-width:960px;margin:32px auto;padding:0 20px;color:#162239;font:16px/1.5 system-ui,sans-serif;overflow-wrap:anywhere}
 h2{font-size:26px;letter-spacing:-.6px;border-bottom:3px solid #07846e;padding:14px 0}
 h3,h4,strong{color:#123859}small,code,article strong,em{display:block}small,code{color:#435570}
 article,section{padding:14px;border:1px solid #b4c7d3;border-radius:8px;margin:12px 0}
 article{background:#f3f7fa;break-inside:avoid}
 [role=region]{white-space:pre-wrap;font:12px monospace;overflow-wrap:anywhere;background:#f3f6fa;padding:6px}
 [role=region] span{display:inline-block;width:3ch;color:#566987}
 mark{display:block;background:#fff1a4;color:#172840}
 b{color:#086f60} [data-tone=FAIL]{color:#a21a38} [data-tone=UNKNOWN]{color:#844500}
 [data-columns]{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:14px}
 li{margin:6px 0} summary{font-weight:600;color:#285675;cursor:pointer}
 h2,h3,h4,summary{break-after:avoid} @media(max-width:540px){[data-columns]{display:block}}
 @media print{body{font-size:11pt;margin:0;padding:0} section{border:0;padding:0}details{display:block}}
 </style></head><body>` +
    root.outerHTML +
    "</body></html>";
  save(
    new Blob([html], { type: "text/html;charset=utf-8" }),
    filename + ".html",
  );
}
