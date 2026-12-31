// Recoloração de sprites por paleta indexada 32×32 (WebGL com fallback CPU bit-compatível).
// ES Module vanilla: zero bundler, zero dependências externas, zero BigInt.

export const PALETA_LARGURA = 32;
export const PALETA_ALTURA = 32;

export const FLAG_NORMAL = 0;
export const FLAG_TINTA = 1;
export const FLAG_RASTRO_BORDA = 2;
export const FLAG_RASTRO_MIOLO = 3;

const TINTA_PADRAO = [0x2a, 0x1b, 0x33];
const RASTRO_BORDA_R = 190;
const RASTRO_BORDA_G = 226;
const RASTRO_BORDA_B = 232;
const RASTRO_MIOLO_R = 255;
const RASTRO_MIOLO_G = 246;
const RASTRO_MIOLO_B = 224;

const VERTEX_SHADER_SRC = `
attribute vec2 a_pos;
varying vec2 v_texCoord;
void main() {
  vec2 pos01 = a_pos * 0.5 + 0.5;
  v_texCoord = vec2(pos01.x, 1.0 - pos01.y);
  gl_Position = vec4(a_pos, 0.0, 1.0);
}
`;

const FRAGMENT_SHADER_SRC = `
#ifdef GL_FRAGMENT_PRECISION_HIGH
precision highp float;
#else
precision mediump float;
#endif
uniform sampler2D u_indice;
uniform sampler2D u_paleta;
uniform vec3 u_tinta;
varying vec2 v_texCoord;
void main() {
  vec4 idx = texture2D(u_indice, v_texCoord);
  if (idx.a < 0.5) { gl_FragColor = vec4(0.0); return; }
  float flag = floor(idx.b * 255.0 + 0.5);
  if (flag > 0.5 && flag < 1.5) { gl_FragColor = vec4(u_tinta, 1.0); return; }
  if (flag > 1.5 && flag < 2.5) { gl_FragColor = vec4(190.0/255.0, 226.0/255.0, 232.0/255.0, 1.0); return; }
  if (flag > 2.5 && flag < 3.5) { gl_FragColor = vec4(1.0, 246.0/255.0, 224.0/255.0, 1.0); return; }
  float tom = floor(idx.g * 255.0 + 0.5);
  float mat = floor(idx.r * 255.0 + 0.5);
  vec2 uv = vec2((tom + 0.5) / 32.0, (mat + 0.5) / 32.0);
  gl_FragColor = vec4(texture2D(u_paleta, uv).rgb, 1.0);
}
`;

const QUAD_VERTICES = new Float32Array([
  -1, -1,
   1, -1,
  -1,  1,
   1,  1,
]);

let modoConfig = 'auto';
let tentouInit = false;
let falhaPermanente = false;
let webglOk = false;
let versaoGL = null;

let sharedCanvas = null;
let gl = null;
let programa = null;
let bufferPos = null;
let texIndice = null;
let texPaleta = null;
let locTinta = null;
let ladoAtual = 0;

let opsGpu = 0;
let opsCpu = 0;
let errosGpu = 0;

function byte(v) {
  const n = Math.round(v);
  if (n < 0) return 0;
  if (n > 255) return 255;
  return n;
}

function comoUint8Array(dados) {
  if (dados instanceof Uint8Array) return dados;
  return new Uint8Array(dados.buffer, dados.byteOffset, dados.byteLength);
}

function limparReferenciasGL() {
  programa = null;
  bufferPos = null;
  texIndice = null;
  texPaleta = null;
  locTinta = null;
  ladoAtual = 0;
}

function aoPerderContexto(ev) {
  ev.preventDefault();
  webglOk = false;
  limparReferenciasGL();
}

function aoRestaurarContexto() {
  limparReferenciasGL();
  falhaPermanente = false;
  webglOk = false;
}

function compilarShader(tipo, fonte) {
  const shader = gl.createShader(tipo);
  if (!shader) return null;
  gl.shaderSource(shader, fonte);
  gl.compileShader(shader);
  if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) {
    gl.deleteShader(shader);
    return null;
  }
  return shader;
}

function criarTexturaNearestClamp() {
  const tex = gl.createTexture();
  if (!tex) return null;
  gl.bindTexture(gl.TEXTURE_2D, tex);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
  return tex;
}

function criarRecursosGL() {
  let vs = null;
  let fs = null;
  let prog = null;
  let buf = null;
  let tIdx = null;
  let tPal = null;

  try {
    vs = compilarShader(gl.VERTEX_SHADER, VERTEX_SHADER_SRC);
    fs = compilarShader(gl.FRAGMENT_SHADER, FRAGMENT_SHADER_SRC);
    if (!vs || !fs) {
      throw new Error('Falha ao compilar shader WebGL');
    }

    prog = gl.createProgram();
    if (!prog) throw new Error('Falha ao criar programa WebGL');
    gl.attachShader(prog, vs);
    gl.attachShader(prog, fs);
    gl.linkProgram(prog);
    if (!gl.getProgramParameter(prog, gl.LINK_STATUS)) {
      throw new Error('Falha ao linkar programa WebGL');
    }
    gl.deleteShader(vs);
    gl.deleteShader(fs);
    vs = null;
    fs = null;

    const locPos = gl.getAttribLocation(prog, 'a_pos');
    const locIndice = gl.getUniformLocation(prog, 'u_indice');
    const locPaleta = gl.getUniformLocation(prog, 'u_paleta');
    const uTinta = gl.getUniformLocation(prog, 'u_tinta');
    if (locPos < 0 || !locIndice || !locPaleta || !uTinta) {
      throw new Error('Uniform ou attribute ausente no shader WebGL');
    }

    buf = gl.createBuffer();
    if (!buf) throw new Error('Falha ao criar buffer WebGL');
    gl.bindBuffer(gl.ARRAY_BUFFER, buf);
    gl.bufferData(gl.ARRAY_BUFFER, QUAD_VERTICES, gl.STATIC_DRAW);

    tIdx = criarTexturaNearestClamp();
    tPal = criarTexturaNearestClamp();
    if (!tIdx || !tPal) throw new Error('Falha ao criar texturas WebGL');

    gl.useProgram(prog);
    gl.uniform1i(locIndice, 0);
    gl.uniform1i(locPaleta, 1);
    gl.enableVertexAttribArray(locPos);
    gl.vertexAttribPointer(locPos, 2, gl.FLOAT, false, 0, 0);

    gl.pixelStorei(gl.UNPACK_ALIGNMENT, 1);
    gl.pixelStorei(gl.UNPACK_PREMULTIPLY_ALPHA_WEBGL, false);
    gl.pixelStorei(gl.UNPACK_FLIP_Y_WEBGL, false);

    gl.activeTexture(gl.TEXTURE1);
    gl.bindTexture(gl.TEXTURE_2D, tPal);
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, PALETA_LARGURA, PALETA_ALTURA, 0, gl.RGBA, gl.UNSIGNED_BYTE, null);

    gl.disable(gl.BLEND);
    gl.disable(gl.DEPTH_TEST);
    gl.disable(gl.CULL_FACE);

    programa = prog;
    bufferPos = buf;
    texIndice = tIdx;
    texPaleta = tPal;
    locTinta = uTinta;
    ladoAtual = 0;
    webglOk = true;
    return true;
  } catch {
    errosGpu += 1;
    if (vs) gl.deleteShader(vs);
    if (fs) gl.deleteShader(fs);
    if (prog) gl.deleteProgram(prog);
    if (buf) gl.deleteBuffer(buf);
    if (tIdx) gl.deleteTexture(tIdx);
    if (tPal) gl.deleteTexture(tPal);
    limparReferenciasGL();
    webglOk = false;
    falhaPermanente = true;
    return false;
  }
}

function garantirWebGL() {
  if (falhaPermanente) return false;
  if (typeof document === 'undefined') {
    tentouInit = true;
    webglOk = false;
    versaoGL = null;
    return false;
  }

  if (!tentouInit) {
    tentouInit = true;
    try {
      sharedCanvas = document.createElement('canvas');
      sharedCanvas.addEventListener('webglcontextlost', aoPerderContexto, false);
      sharedCanvas.addEventListener('webglcontextrestored', aoRestaurarContexto, false);

      const opcoes = {
        alpha: true,
        antialias: false,
        depth: false,
        stencil: false,
        premultipliedAlpha: false,
        preserveDrawingBuffer: false,
      };
      gl = sharedCanvas.getContext('webgl2', opcoes);
      if (gl) {
        versaoGL = 'webgl2';
      } else {
        gl = sharedCanvas.getContext('webgl', opcoes);
        versaoGL = gl ? 'webgl' : null;
      }
    } catch {
      errosGpu += 1;
      gl = null;
      versaoGL = null;
    }

    if (!gl) {
      webglOk = false;
      falhaPermanente = true;
      return false;
    }
  }

  if (!gl) return false;
  if (typeof gl.isContextLost === 'function' && gl.isContextLost()) {
    webglOk = false;
    limparReferenciasGL();
    return false;
  }
  if (!programa) {
    return criarRecursosGL();
  }
  return webglOk;
}

/**
 * Gera a textura de paleta 32×32 RGBA (eixo X = tom 0..31, eixo Y = material 0..31).
 * Interpola linearmente rampas com 1, 2, 4, 8, 16 ou 32 paradas e preenche materiais
 * ausentes ou vazios com `tintaRGB` (alpha 255).
 *
 * @param {Array<Array<[number, number, number]>> | Record<number, Array<[number, number, number]>>} rampasPorMaterial
 * @param {[number, number, number]} [tintaRGB]
 * @returns {Uint8Array}
 */
export function criarPaleta32x32(rampasPorMaterial, tintaRGB = TINTA_PADRAO) {
  const paleta = new Uint8Array(PALETA_LARGURA * PALETA_ALTURA * 4);
  const tr = byte(tintaRGB[0]);
  const tg = byte(tintaRGB[1]);
  const tb = byte(tintaRGB[2]);
  const maxTom = PALETA_LARGURA - 1;

  for (let m = 0; m < PALETA_ALTURA; m += 1) {
    const rampa = rampasPorMaterial ? rampasPorMaterial[m] : null;
    const baseLinha = m * PALETA_LARGURA * 4;

    if (!Array.isArray(rampa) || rampa.length === 0) {
      for (let t = 0; t < PALETA_LARGURA; t += 1) {
        const o = baseLinha + t * 4;
        paleta[o] = tr;
        paleta[o + 1] = tg;
        paleta[o + 2] = tb;
        paleta[o + 3] = 255;
      }
      continue;
    }

    const n = rampa.length;
    if (n === 1) {
      const cr = byte(rampa[0][0]);
      const cg = byte(rampa[0][1]);
      const cb = byte(rampa[0][2]);
      for (let t = 0; t < PALETA_LARGURA; t += 1) {
        const o = baseLinha + t * 4;
        paleta[o] = cr;
        paleta[o + 1] = cg;
        paleta[o + 2] = cb;
        paleta[o + 3] = 255;
      }
      continue;
    }

    const maxParada = n - 1;
    for (let t = 0; t < PALETA_LARGURA; t += 1) {
      const pos = (t / maxTom) * maxParada;
      const i0 = Math.floor(pos);
      const i1 = i0 < maxParada ? i0 + 1 : maxParada;
      const f = pos - i0;
      const c0 = rampa[i0];
      const c1 = rampa[i1];
      const o = baseLinha + t * 4;
      paleta[o] = byte(c0[0] + (c1[0] - c0[0]) * f);
      paleta[o + 1] = byte(c0[1] + (c1[1] - c0[1]) * f);
      paleta[o + 2] = byte(c0[2] + (c1[2] - c0[2]) * f);
      paleta[o + 3] = 255;
    }
  }

  return paleta;
}

/**
 * Recolore uma imagem de índices RGBA (`lado × lado`) na CPU, bit-compatível com o shader WebGL.
 *
 * @param {Uint8Array | Uint8ClampedArray} indiceRGBA
 * @param {number} lado
 * @param {Uint8Array | Uint8ClampedArray} paleta32x32
 * @param {[number, number, number]} [tintaRGB]
 * @returns {Uint8ClampedArray}
 */
function buffersValidos(indiceRGBA, lado, paleta32x32) {
  return (
    Number.isInteger(lado) &&
    lado > 0 &&
    ArrayBuffer.isView(indiceRGBA) &&
    ArrayBuffer.isView(paleta32x32) &&
    indiceRGBA.byteLength >= lado * lado * 4 &&
    paleta32x32.byteLength >= PALETA_LARGURA * PALETA_ALTURA * 4
  );
}

function contextoAtivo() {
  return (
    modoConfig !== 'cpu' &&
    webglOk &&
    gl !== null &&
    !(typeof gl.isContextLost === 'function' && gl.isContextLost())
  );
}

export function recolorirCPU(indiceRGBA, lado, paleta32x32, tintaRGB = TINTA_PADRAO) {
  opsCpu += 1;
  if (!buffersValidos(indiceRGBA, lado, paleta32x32)) {
    return new Uint8ClampedArray(0);
  }
  const idx = comoUint8Array(indiceRGBA);
  const pal = comoUint8Array(paleta32x32);

  const totalBytes = lado * lado * 4;
  const saida = new Uint8ClampedArray(totalBytes);
  const tr = byte(tintaRGB[0]);
  const tg = byte(tintaRGB[1]);
  const tb = byte(tintaRGB[2]);
  const maxMat = PALETA_ALTURA - 1;
  const maxTom = PALETA_LARGURA - 1;

  for (let i = 0; i < totalBytes; i += 4) {
    if (idx[i + 3] < 128) continue;

    const flag = idx[i + 2];
    if (flag === FLAG_TINTA) {
      saida[i] = tr;
      saida[i + 1] = tg;
      saida[i + 2] = tb;
      saida[i + 3] = 255;
      continue;
    }
    if (flag === FLAG_RASTRO_BORDA) {
      saida[i] = RASTRO_BORDA_R;
      saida[i + 1] = RASTRO_BORDA_G;
      saida[i + 2] = RASTRO_BORDA_B;
      saida[i + 3] = 255;
      continue;
    }
    if (flag === FLAG_RASTRO_MIOLO) {
      saida[i] = RASTRO_MIOLO_R;
      saida[i + 1] = RASTRO_MIOLO_G;
      saida[i + 2] = RASTRO_MIOLO_B;
      saida[i + 3] = 255;
      continue;
    }

    const mat = idx[i] > maxMat ? maxMat : idx[i];
    const tom = idx[i + 1] > maxTom ? maxTom : idx[i + 1];
    const p = (mat * PALETA_LARGURA + tom) * 4;
    saida[i] = pal[p];
    saida[i + 1] = pal[p + 1];
    saida[i + 2] = pal[p + 2];
    saida[i + 3] = 255;
  }

  return saida;
}

/**
 * Recolore uma imagem de índices RGBA (`lado × lado`) via WebGL ou fallback CPU.
 *
 * No modo `'webgl'`, `origem` é o canvas compartilhado interno: o chamador deve
 * copiá-lo ou desenhá-lo imediatamente no mesmo turno síncrono antes da próxima
 * chamada a `recolorirGPU`.
 *
 * @param {Uint8Array | Uint8ClampedArray} indiceRGBA
 * @param {number} lado
 * @param {Uint8Array | Uint8ClampedArray} paleta32x32
 * @param {[number, number, number]} [tintaRGB]
 * @returns {{ origem: HTMLCanvasElement, modo: 'webgl' } | { pixels: Uint8ClampedArray, modo: 'cpu' }}
 */
export function recolorirGPU(indiceRGBA, lado, paleta32x32, tintaRGB = TINTA_PADRAO) {
  if (modoConfig === 'cpu' || !buffersValidos(indiceRGBA, lado, paleta32x32)) {
    return { pixels: recolorirCPU(indiceRGBA, lado, paleta32x32, tintaRGB), modo: 'cpu' };
  }

  if (!garantirWebGL()) {
    return { pixels: recolorirCPU(indiceRGBA, lado, paleta32x32, tintaRGB), modo: 'cpu' };
  }

  try {
    const idxBytes = comoUint8Array(indiceRGBA);
    const palBytes = comoUint8Array(paleta32x32);

    gl.activeTexture(gl.TEXTURE0);
    gl.bindTexture(gl.TEXTURE_2D, texIndice);
    if (ladoAtual !== lado) {
      sharedCanvas.width = lado;
      sharedCanvas.height = lado;
      ladoAtual = lado;
      gl.viewport(0, 0, lado, lado);
      gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, lado, lado, 0, gl.RGBA, gl.UNSIGNED_BYTE, null);
    }
    gl.texSubImage2D(gl.TEXTURE_2D, 0, 0, 0, lado, lado, gl.RGBA, gl.UNSIGNED_BYTE, idxBytes);

    gl.activeTexture(gl.TEXTURE1);
    gl.bindTexture(gl.TEXTURE_2D, texPaleta);
    gl.texSubImage2D(
      gl.TEXTURE_2D,
      0,
      0,
      0,
      PALETA_LARGURA,
      PALETA_ALTURA,
      gl.RGBA,
      gl.UNSIGNED_BYTE,
      palBytes,
    );

    gl.uniform3f(
      locTinta,
      byte(tintaRGB[0]) / 255,
      byte(tintaRGB[1]) / 255,
      byte(tintaRGB[2]) / 255,
    );

    gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
    if (typeof gl.isContextLost === 'function' && gl.isContextLost()) {
      errosGpu += 1;
      webglOk = false;
      limparReferenciasGL();
      return { pixels: recolorirCPU(indiceRGBA, lado, paleta32x32, tintaRGB), modo: 'cpu' };
    }
    opsGpu += 1;
    return { origem: sharedCanvas, modo: 'webgl' };
  } catch {
    errosGpu += 1;
    if (gl && typeof gl.isContextLost === 'function' && gl.isContextLost()) {
      webglOk = false;
      limparReferenciasGL();
    }
    return { pixels: recolorirCPU(indiceRGBA, lado, paleta32x32, tintaRGB), modo: 'cpu' };
  }
}

/**
 * Define o modo de recoloração: `'auto' | 'webgl' | 'cpu'`.
 *
 * @param {'auto' | 'webgl' | 'cpu'} modo
 */
export function setModoGPU(modo) {
  if (modo === 'auto' || modo === 'webgl' || modo === 'cpu') {
    modoConfig = modo;
  }
}

/**
 * Retorna a configuração e o estado atual do backend WebGL.
 *
 * @returns {{ modoConfig: 'auto' | 'webgl' | 'cpu', ativo: boolean, webglOk: boolean, versaoGL: string | null }}
 */
export function getConfigGPU() {
  if (modoConfig !== 'cpu' && !tentouInit && typeof document !== 'undefined') garantirWebGL();
  return {
    modoConfig,
    ativo: contextoAtivo(),
    webglOk,
    versaoGL,
  };
}

/**
 * Retorna configuração, estado WebGL e contadores de uso/erro.
 *
 * @returns {{ modoConfig: 'auto' | 'webgl' | 'cpu', ativo: boolean, webglOk: boolean, versaoGL: string | null, opsGpu: number, opsCpu: number, errosGpu: number }}
 */
export function getStatsGPU() {
  if (modoConfig !== 'cpu' && !tentouInit && typeof document !== 'undefined') garantirWebGL();
  return {
    modoConfig,
    ativo: contextoAtivo(),
    webglOk,
    versaoGL,
    opsGpu,
    opsCpu,
    errosGpu,
  };
}

/**
 * Zera os contadores de operações e erros.
 */
export function resetStatsGPU() {
  opsGpu = 0;
  opsCpu = 0;
  errosGpu = 0;
}
