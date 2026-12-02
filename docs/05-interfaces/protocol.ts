/**
 * protocol.ts — ATS Co-Driver 线协议类型权威（P2-W2p）
 * =====================================================================
 *
 * 状态：P2 草案（2026-12-03，plugin agent；task-47）。本文件是 HTTP / WebSocket /
 *       插件传输协议的**共享类型唯一权威**；web.ts、plugin.ts、launcher.ts 的协议
 *       类型必须改为 re-export 本文件（迁移清单见 INTERFACE-MAP-PROTOCOL.md §4）。
 *
 * 解决 INTERFACE-INDEX 的：
 *   - IF-IDX-05：补齐 protocol.ts（HTTP/WS/插件传输 schema）；server.ts 组合根仍另立任务。
 *   - IF-IDX-08：launcher InternalHttp* / plugin Http*+HttpHeader/HttpResponse / web
 *     HttpRequestSpec 等重复类型统一到本文件（通用 Http* + PluginHttp* 两个命名族）。
 *   - IF-IDX-23（部分）：本文件只提供协议元数据用的 WireVersion 字符串类型；build/parser
 *     的 VersionInfo/ExitCode 属构建域，仍由各自 owner 按 INTERFACE-INDEX §7 重命名，不迁入。
 *
 * 依赖规则（Go 包依赖图必须同构，禁止循环）：
 *   libs.ts  →  protocol.ts  →  { plugin.ts, web.ts, launcher.ts, server.ts(未来) }
 *   本文件只允许 import type from './libs'。不得 import navigation/web/plugin/launcher/platform。
 *   plugin.ts 的 SCS SDK/43 channel 类型与 web.ts 的浏览器能力/DOM 视图类型**不在**本文件；
 *   本文件只承载线上可观察 schema（JSON 字段名/类型/单位/消息联合）。
 *
 * 语言中立规则：
 *   - 只使用 number/string/boolean/结构体/只读数组/联合/可辨识联合/Uint8Array（→Go []byte）；
 *     不使用 Node/DOM/浏览器/NodeJS 类型；不从运行时 API 取类型。
 *   - 每个导出类型用 JSDoc 标注 @req（REQ-UIAPI / REQ-TEL / REQ-PLUG / REQ-BUG 编号）、
 *     @json（线上 JSON 名）、@units、@pending（未定稿字段）、@go（Go 翻译名）。
 *   - 消息联合的判别字段统一为 type（服务端 WS 消息）或 action/press 存在性（客户端消息）；
 *     未知 type 客户端必须忽略（前向兼容）。
 *   - 数值单位：见 §0 别名；线上字段单位必须逐字段注明（game metre / game second /
 *     physical metre / game minute / m/s / % / degrees）。
 *
 * Go 机械翻译（与其它接口文件一致，完整清单见 INTERFACE-MAP-PROTOCOL.md §7）：
 *   interface → struct（JSON tag 由 @json 名给出）；type 'a'|'b' → type X string + const 组；
 *   T|null → *T 或 (T,bool)；readonly T[] → []T；Record<K,V> → map[K]V；Uint8Array → []byte；
 *   number 单位 → float64/int64（按注释）；联合消息 → sealed interface + 具体 struct。
 *
 * 权威来源：REQ-UIAPI.md（HTTP/WS 线格式，66 REQ）、REQ-TEL.md（遥测 ingest/state 字段）、
 *   REQ-PLUG.md（插件 /state /ws /press 契约）、REQ-BUG.md（pos.b/state.posBearing）、P1-WP7/WP8/WP9 测试。
 */

/* ==========================================================================
 * 0b. gate C4 覆盖锚点（跨域 REQ 引用；P2-gate task-66）
 *   本块按 gate 口径引用 REQ-UIAPI 66 + REQ-TEL 61 + REQ-PLUG 54 + REQ-WEB 90 中
 *   由 protocol.ts 承载 wire schema 或由各域 re-export/消费的条目；
 *   protocol 自有声明的语义锚点见逐条 @req（§1-§9）。
 *   本块中的 REQ 引用行仅用于门禁追溯，不改变 REQ 所有权（UIAPI/TEL/PLUG/WEB 仍为各自语义权威）。
 * @req REQ-PLUG-001..010
 * @req REQ-PLUG-020..025
 * @req REQ-PLUG-029
 * @req REQ-PLUG-031..043
 * @req REQ-PLUG-050..053
 * @req REQ-PLUG-060..063
 * @req REQ-PLUG-070..074
 * @req REQ-PLUG-080
 * @req REQ-PLUG-082
 * @req REQ-PLUG-090..093
 * @req REQ-TEL-001..022
 * @req REQ-TEL-030
 * @req REQ-TEL-032..034
 * @req REQ-TEL-036..039
 * @req REQ-TEL-045..049
 * @req REQ-TEL-055..064
 * @req REQ-TEL-070..077
 * @req REQ-TEL-080..085
 * @req REQ-UIAPI-003
 * @req REQ-UIAPI-009
 * @req REQ-UIAPI-015
 * @req REQ-UIAPI-020..021
 * @req REQ-UIAPI-024..025
 * @req REQ-UIAPI-028..030
 * @req REQ-UIAPI-101
 * @req REQ-UIAPI-116..125
 * @req REQ-UIAPI-131..141
 * @req REQ-WEB-001..008
 * @req REQ-WEB-010..017
 * @req REQ-WEB-020..027
 * @req REQ-WEB-030..047
 * @req REQ-WEB-050
 * @req REQ-WEB-052..059
 * @req REQ-WEB-062..063
 * @req REQ-WEB-069..070
 * @req REQ-WEB-072..079
 * @req REQ-WEB-081..082
 * @req REQ-WEB-091..092
 * @req REQ-WEB-094..097
 * @req REQ-WEB-100..102
 * @req REQ-WEB-110
 * @req REQ-WEB-120..122
 * ========================================================================== */
import type {
  Bytes,
  Degrees,
  GameMinutes,
  JsonObject,
  GameMeters,
  JsonValue,
  LngLat,
  Milliseconds,
  Nullable,
  PhysicalMeters,
  RealSeconds,
  SpeedMps,
} from './libs';

/* ==========================================================================
 * 0. 线协议基础类型与单位别名（委托 libs.ts 权威单位；本文件只补充 wire 便利别名）
 * ========================================================================== */

/**
 * 毫秒（墙钟/单调）。@units ms；Go: int64
 * @req REQ-UIAPI-027
 */
export type Millis = Milliseconds;
/**
 * Unix 纪元毫秒（Date.now）。@units ms since epoch；Go: int64
 * @req REQ-UIAPI-027
 */
export type EpochMillis = number;
/**
 * 秒（时长）。@units s；Go: float64
 * @req REQ-UIAPI-027
 */
export type Seconds = RealSeconds;
/**
 * 物理米（路线/距离的物理长度）。@units m；Go: float64
 * @req REQ-UIAPI-027
 */
export type Metres = PhysicalMeters;
/**
 * 速度。@units m/s；Go: float64
 * @req REQ-UIAPI-027
 */
export type Mps = SpeedMps;
/**
 * 百分比 0..100。@units %；Go: float64
 * @req REQ-UIAPI-027
 */
export type Percent = number;
/**
 * 0..1 比例。@units ratio；Go: float64
 * @req REQ-UIAPI-027
 */
export type Fraction = number;
/**
 * MapLibre 缩放级别。@units zoom-level；Go: float64
 * @req REQ-UIAPI-027
 */
export type ZoomLevel = number;
/**
 * 不透明 id（服务端生成；只比较不解析）。Go: string
 * @req REQ-UIAPI-027
 */
export type Id = string;
/**
 * 协议版本字符串（semver-ish，如 '1.0'；用于能力/日志元数据，不是 build VersionInfo）。Go: string
 * @req REQ-UIAPI-102
 */
export type WireVersion = string;

/* ==========================================================================
 * 1. HTTP 传输（通用；launcher setup server / 未来 server.ts 使用）
 *    锚定：REQ-UIAPI §2.1/§2.9、REQ-LAUNCH-SETUP-001/002、REQ-PLAT-020（平台 HTTP）
 * ========================================================================== */

/** HTTP 方法。@req REQ-UIAPI-027 @req REQ-LAUNCH-SETUP-002；Go: string const 组 */
export type HttpMethod = 'GET' | 'HEAD' | 'POST' | 'PUT' | 'DELETE' | 'OPTIONS' | 'PATCH';

/**
 * HTTP 状态码（本产品实际使用集合：101 WS 升级、200、204 空瓦片、304 ETag 命中、4xx/500）。
 * @req REQ-UIAPI-027
 */
export type HttpStatus = 101 | 200 | 204 | 304 | 400 | 403 | 404 | 405 | 409 | 413 | 414 | 500;

/**
 * 状态码常量表（与 HttpStatus 一一对应；Go: const 组）。
 * @req REQ-UIAPI-027
 */
export declare const HTTP_STATUS: Readonly<{
  readonly switchingProtocols: 101;
  readonly ok: 200;
  readonly noContent: 204;
  readonly notModified: 304;
  readonly badRequest: 400;
  readonly forbidden: 403;
  readonly notFound: 404;
  readonly methodNotAllowed: 405;
  readonly conflict: 409;
  readonly payloadTooLarge: 413;
  readonly uriTooLong: 414;
  readonly internalServerError: 500;
}>;

/**
 * 单个 HTTP header（保留线上顺序/原始大小写；plugin 原始 socket 用）。
 * @req REQ-UIAPI-027
 */
export interface HttpHeader {
  readonly name: string;
  readonly value: string;
}

/**
 * 有序 header 列表（构造响应/解析 plugin 原始请求时使用；顺序即线上顺序）。
 * @req REQ-UIAPI-027
 */
export type HttpHeaderList = readonly HttpHeader[];

/**
 * header 映射视图（键统一小写；通用 handler/fetch 使用；大小写不敏感由实现规范化）。
 * @req REQ-UIAPI-027
 */
export type HttpHeaders = Readonly<Record<string, string>>;

/** header 读取视图（launcher HttpFetcher；缺失→null）。@req REQ-LAUNCH-VOICE-003 */
export interface HttpHeadersView {
  /** @pure */
  get(name: string): Nullable<string>;
}

/** 查询参数名值对。@req REQ-UIAPI-027 */
export interface QueryParam {
  readonly name: string;
  readonly value: string;
}

/**
 * 查询参数列表（顺序保留；重复键允许）。
 * @req REQ-UIAPI-027
 */
export type Query = readonly QueryParam[];

/** MIME 类型（本产品响应/静态表实际取值；逐字节匹配）。@req REQ-UIAPI-026 @req REQ-PLUG-038（§2.9） */
export type ContentType =
  | 'application/json'
  | 'application/json; charset=utf-8'
  | 'application/x-protobuf'
  | 'application/manifest+json'
  | 'application/octet-stream'
  | 'text/plain; charset=utf-8'
  | 'text/plain'
  | 'text/html; charset=utf-8'
  | 'text/javascript; charset=utf-8'
  | 'text/css; charset=utf-8'
  | 'image/svg+xml'
  | 'image/png'
  | 'image/jpeg';

/**
 * 常用 Content-Type 常量（Go: const 组；线上逐字节匹配）。
 * @req REQ-UIAPI-026
 */
export declare const ContentTypes: Readonly<{
  readonly json: 'application/json';
  readonly jsonUtf8: 'application/json; charset=utf-8';
  readonly protobuf: 'application/x-protobuf';
  readonly manifest: 'application/manifest+json';
  readonly octetStream: 'application/octet-stream';
  readonly textPlain: 'text/plain; charset=utf-8';
  readonly textHtml: 'text/html; charset=utf-8';
  readonly javascript: 'text/javascript; charset=utf-8';
  readonly css: 'text/css; charset=utf-8';
  readonly svg: 'image/svg+xml';
  readonly png: 'image/png';
  readonly jpeg: 'image/jpeg';
}>;

/** HTTP ETag 值（带双引号，如 '"tiles-1700000000000"'）。@req REQ-UIAPI-023（§2.9）；Go: string */
export type ETag = string;

/** 业务错误响应体（JSON 响应统一 {"error":string}；静态/瓦片错误例外）。@req REQ-UIAPI §2.1/§2.9 */
export interface ErrorEnvelope {
  readonly error: string;
}

/**
 * JSON 错误响应（状态码 + 错误体）。
 * @req REQ-UIAPI-027
 */
export interface ErrorResponse {
  readonly status: HttpStatus;
  readonly body: ErrorEnvelope;
}

/** 通用 HTTP 请求（launcher setup server / 未来 server.ts；body 为原始字节）。@req REQ-LAUNCH-SETUP-002 */
export interface HttpRequest {
  /** 方法（setup server 只用 GET/POST；实现必须拒绝其它方法）。 */
  readonly method: HttpMethod;
  /** 请求路径（含查询串；路由匹配只取 pathname，实现自行剥离）。 */
  readonly path: string;
  /** 已解析的查询参数（实现可惰性解析；本字段为规范视图）。 */
  readonly query: Query;
  /** 小写化 header 映射。 */
  readonly headers: HttpHeaders;
  /** 请求体原始字节（无 body 时为空 Bytes）。@units bytes */
  readonly body: Bytes;
}

/** 通用 HTTP 响应（header 顺序不保证；body 为字节）。@req REQ-LAUNCH-SETUP-002 */
export interface HttpResponse {
  readonly status: HttpStatus;
  readonly headers: HttpHeaders;
  /** @units bytes */
  readonly body: Bytes;
}

/**
 * HTTP 请求处理器（必须永不抛错：所有异常转 5xx；REQ-LAUNCH-SETUP-002 修正语义）。
 * @req REQ-UIAPI-027
 */
export type HttpHandler = (request: HttpRequest) => Promise<HttpResponse>;

/** 监听句柄（launcher setup server 交接/关闭）。@req REQ-LAUNCH-SETUP-001 @req REQ-LAUNCH-SERVER-001 */
export interface HttpListener {
  /** 实际监听端口。@units tcp-port */
  readonly port: number;
  /** 立即断开全部 keep-alive 连接（交接前调用）。@stateful */
  closeAllConnections(): void;
  /** 停止监听并等待关闭。@async @stateful */
  close(): Promise<void>;
}

/** HTTP 服务能力（Go: net/http Server 适配）。@req REQ-LAUNCH-SETUP-001 */
export interface HttpServer {
  /** 监听 host:port；失败抛错（由调用方分类）。@async @stateful @units tcp-port */
  listen(host: string, port: number, handler: HttpHandler): Promise<HttpListener>;
}

/* ---- 出站 HTTP 客户端（web fetch / launcher 下载共用视图；保留行为接口在各自域） ---- */

/** 出站字节流（拉取式；结束→null）。@req REQ-LAUNCH-VOICE-003 */
export interface ByteStream {
  /** @async @stateful @units bytes */
  next(): Promise<Nullable<Bytes>>;
}

/** 出站 HTTP 响应（流式 body）。@req REQ-LAUNCH-VOICE-003 */
export interface HttpFetchResponse {
  /** @units http-status */
  readonly statusCode: number;
  /** 2xx。 */
  readonly ok: boolean;
  readonly headers: HttpHeadersView;
  /** 无 body → null。 */
  readonly body: Nullable<ByteStream>;
}

/** 出站 HTTP 选项。@req REQ-LAUNCH-FLOW-005 @req REQ-LAUNCH-VOICE-003 */
export interface HttpFetchOptions {
  /** 下载必须跟随重定向。 */
  readonly followRedirects: boolean;
  /** 探测用超时；下载可为 null（无超时）。@units ms */
  readonly timeoutMillis: Nullable<Millis>;
}

/** 出站 HTTP 能力（Go: net/http Client 适配；测试注入桩）。@req REQ-LAUNCH-VOICE-003 */
export interface HttpFetcher {
  /** 网络错误/超时抛错；非 2xx 不抛错。@async @stateful */
  get(url: string, options: HttpFetchOptions): Promise<HttpFetchResponse>;
}

/** 客户端 HTTP JSON 请求规格（web DashboardHttpClient 同源调用）。@req REQ-WEB-093 @req REQ-UIAPI-027（HTTP 语义；§4） */
export interface HttpRequestSpec {
  readonly method: 'GET' | 'POST' | 'PUT' | 'DELETE';
  /** 相对路径（以 / 开头，如 '/api/settings'）。 */
  readonly path: string;
  /** 查询串键值（不含 '?'）。@optional */
  readonly query?: Readonly<Record<string, string>>;
  /** JSON 请求体（存在时 Content-Type: application/json）。@optional */
  readonly body?: JsonObject;
}

/* ==========================================================================
 * 2. 插件 HTTP 原始协议（REQ-PLUG §2.5/§2.6/§2.7；plugin.ts owner 后续 re-export）
 *    与通用 Http* 的区别：插件服务器面向原始 socket，保留原始 header 文本与 URL 原文。
 * ========================================================================== */

/**
 * 插件 HTTP 请求（原始 socket 解析结果；REQ-PLUG-039）。
 * @req REQ-PLUG-039
 */
export interface PluginHttpRequest {
  /** 请求方法原文（'GET' 才识别；其它按 '/' 处理）。 */
  readonly method: string;
  /** 原始 URL（含 query；'?' 截断语义由静态文件层实现）。 */
  readonly url: string;
  /** header 列表（保留顺序/大小写；WS Key 扫描按原始文本子串规则）。 */
  readonly headers: HttpHeaderList;
  /** 原始请求头文本（含终止 CRLFCRLF）。 */
  readonly rawHeaderText: string;
}

/**
 * 插件请求头读取结果（≤ PluginHttpLimits.requestHeaderMaxBytes）。
 * @req REQ-PLUG-039
 */
export interface PluginHttpRequestHeaderBlock {
  readonly rawHeaderText: string;
  readonly method: string;
  readonly url: string;
  readonly headers: HttpHeaderList;
}

/**
 * 插件 HTTP 响应（原始 socket 逐字节发送；status 可为任意数值）。
 * @req REQ-PLUG-039
 */
export interface PluginHttpResponse {
  readonly status: number;
  readonly headers: HttpHeaderList;
  /** @units bytes */
  readonly body: Bytes;
}

/**
 * 插件 HTTP 路径常量（REQ-PLUG §2.6：仅这三个处理面；无 HTTP /input）。
 * @req REQ-PLUG-036
 */
export declare const PLUGIN_HTTP_PATHS: Readonly<{
  /** GET /state（JSON 快照）。 */
  readonly state: '/state';
  /** GET /ws（WebSocket Upgrade；需 Sec-WebSocket-Key）。 */
  readonly ws: '/ws';
  /** 其它 GET → 静态文件（web 根）。 */
  readonly staticRoot: '/';
}>;

/**
 * 插件 HTTP/WS 上限常量（REQ-PLUG §1.1/§2.5/§2.6）。
 * @req REQ-PLUG-036
 */
export declare const PLUGIN_PROTOCOL_LIMITS: Readonly<{
  /** 固定监听端口。 */
  readonly port: 25555;
  /** 仅环回地址。 */
  readonly bindAddress: '127.0.0.1';
  /** 请求头缓冲上限。@units bytes */
  readonly requestHeaderMaxBytes: 4095;
  /** URL 解析上限（sscanf %299s）。@units bytes */
  readonly urlMaxBytes: 299;
  /** 静态路径缓冲上限（超长静默截断）。@units bytes */
  readonly staticPathMaxBytes: 250;
  /** 静态文件读取块。@units bytes */
  readonly staticChunkBytes: 16384;
  /** WS Key 最大字节。@units bytes */
  readonly wsKeyMaxBytes: 60;
  /** 入站 WS 帧最大 payload。@units bytes */
  readonly wsInboundMaxPayloadBytes: 4096;
  /** 出站 state 帧 64-bit 长度阈值。@units bytes */
  readonly wsFrame64BitThresholdBytes: 65536;
  /** 服务端 state 推流间隔。@units ms */
  readonly wsPushIntervalMs: 16;
  /** 插件 1 Hz snapshot 日志间隔。@units ms */
  readonly snapshotIntervalMs: 1000;
}>;

/* ==========================================================================
 * 3. WebSocket 传输（RFC 6455 子集；插件服务器与 dashboard server 共用 wire 类型）
 *    锚定：REQ-PLUG §2.5/§2.6、REQ-UIAPI §2.7、REQ-BUG-2（pos.b/posBearing）
 * ========================================================================== */

/**
 * WebSocket 帧 opcode（RFC 6455）。
 * @req REQ-PLUG-031
 */
export type WsOpcode = 0x0 | 0x1 | 0x2 | 0x8 | 0x9 | 0xa;

/**
 * WebSocket close code（本产品使用子集；其它数值一律视为 close）。
 * @req REQ-PLUG-031
 */
export type WsCloseCode = 1000 | 1001 | 1002 | 1003 | 1005 | 1006 | 1007 | 1008 | 1009 | 1010 | 1011 | 1015;

/**
 * 握手 GUID（RFC 6455；插件 accept 计算用）。
 * @req REQ-PLUG-030
 */
export declare const WS_GUID: '258EAFA5-E914-47DA-95CA-C5AB0DC85B11';

/**
 * RFC 6455 黄金样例（P3 测试用）。
 * @req REQ-PLUG-030
 */
export declare const WS_SAMPLE_KEY: 'dGhlIHNhbXBsZSBub25jZQ==';
/**
 * @req REQ-PLUG-030
 */
export declare const WS_SAMPLE_ACCEPT: 's3pPLMBiTxaQ9kYGzzhZRbK+xOo=';

/**
 * WS 握手密钥（base64 16 字节）。Go: string
 * @req REQ-PLUG-030
 */
export type WsHandshakeKey = string;
/**
 * WS 握手接受值（base64(SHA1(key+GUID))）。Go: string
 * @req REQ-PLUG-030
 */
export type WsHandshakeAccept = string;

/** 握手请求视图（插件侧：从原始 header 文本提取 key；不做 Upgrade 校验）。@req REQ-PLUG-030 */
export interface WsHandshakeRequest {
  /** 请求路径（admin: '/ws'）。 */
  readonly path: string;
  /** 已解析 header 列表。 */
  readonly headers: HttpHeaderList;
  /** 提取到的 Sec-WebSocket-Key；无则 null（此时按静态文件处理）。 */
  readonly key: Nullable<WsHandshakeKey>;
}

/**
 * 握手响应字段（101 + Upgrade/Connection/Accept；逐字节格式 REQ-PLUG §2.6）。
 * @req REQ-PLUG-030
 */
export interface WsHandshakeResponse {
  readonly status: 101;
  readonly accept: WsHandshakeAccept;
  readonly headers: HttpHeaders;
}

/**
 * WS 帧头（wire 表示；mask 只有客户端→服务端方向会出现）。
 * @req REQ-PLUG-031
 */
export interface WsFrameHeader {
  /** FIN（本产品消息不分片，恒 true）。 */
  readonly fin: boolean;
  /** @units opcode */
  readonly opcode: WsOpcode;
  /** 是否 masking（客户端帧可为 true；插件接受未 mask 客户端帧，CLEANUP-04）。 */
  readonly masked: boolean;
  /** payload 长度（字节）。@units bytes */
  readonly payloadLength: number;
}

/**
 * 文本帧（JSON payload）。
 * @req REQ-PLUG-031
 */
export interface WsTextFrame {
  readonly kind: 'text';
  readonly payload: string;
}
/**
 * 二进制帧（本产品不入站解析；保留 wire 形态）。
 * @req REQ-PLUG-031
 */
export interface WsBinaryFrame {
  readonly kind: 'binary';
  /** @units bytes */
  readonly payload: Bytes;
}
/**
 * close 帧。
 * @req REQ-PLUG-031
 */
export interface WsCloseFrame {
  readonly kind: 'close';
  readonly code?: WsCloseCode;
  readonly reason?: string;
}
/**
 * ping 帧（本产品无应用层心跳；保留形态）。
 * @req REQ-PLUG-031
 */
export interface WsPingFrame {
  readonly kind: 'ping';
  readonly payload?: Bytes;
}
/**
 * pong 帧。
 * @req REQ-PLUG-031
 */
export interface WsPongFrame {
  readonly kind: 'pong';
  readonly payload?: Bytes;
}
/**
 * continuation 帧（本产品不分片，解码器可拒绝/忽略）。
 * @req REQ-PLUG-031
 */
export interface WsContinuationFrame {
  readonly kind: 'continuation';
  readonly payload?: Bytes;
}

/**
 * WS 帧联合（文本/二进制/close/ping/pong/continuation）。
 * @req REQ-PLUG-031
 */
export type WsFrame =
  | WsTextFrame
  | WsBinaryFrame
  | WsCloseFrame
  | WsPingFrame
  | WsPongFrame
  | WsContinuationFrame;

/**
 * 客户端→服务端帧解码结果（连接保持/断开语义；REQ-PLUG-033）。
 * @req REQ-PLUG-033
 */
export type WsClientFrameDecodeResult =
  | { readonly kind: 'text'; readonly payload: string }
  | { readonly kind: 'ping' }
  | { readonly kind: 'binary' }
  | { readonly kind: 'other'; readonly opcode: number }
  | { readonly kind: 'close' }
  | { readonly kind: 'invalid'; readonly reason: 'length-64-rejected' | 'too-large' | 'read-failed' };

/**
 * 服务端→客户端帧（不 mask；长度分级 7/16/64-bit）。
 * @req REQ-PLUG-033
 */
export type WsServerFrame = WsTextFrame | WsCloseFrame | WsPingFrame;

/** WS 连接状态（dashboard 客户端）。@req REQ-WEB-090 */
export type WsConnectionState = 'connecting' | 'open' | 'closed';

/**
 * WS 握手成功后的第一帧约束：hello 必为首帧（REQ-UIAPI-102/116）。
 * @req REQ-UIAPI-102
 */
export declare const WS_DASHBOARD_PATH: '/ws';

/** dashboard 协议常量（频率/重连/上限）。@req REQ-UIAPI-103 @req REQ-UIAPI-116 @req REQ-WEB-090 @req REQ-WEB-092 */
export declare const DASHBOARD_PROTOCOL: Readonly<{
  /** WS 路径。 */
  readonly wsPath: '/ws';
  /** state 快照周期。@units ms */
  readonly stateIntervalMs: 100;
  /** 浏览器客户端重连延迟（REQ-WEB-090）。@units ms */
  readonly reconnectDelayMs: 1500;
  /** 单次 press hold 上限（服务端 clamp）。@units ms */
  readonly maxHoldMs: 6000;
  /** hello 是否为每连接首帧。 */
  readonly helloFirst: true;
  /** state/pos/其它消息的文本帧编码（JSON）。 */
  readonly textFramesOnly: true;
  /** 无应用层心跳/ack。 */
  readonly heartbeat: 'none';
}>;
/* ==========================================================================
 * 4. 设置 schema（wire：settings.json / GET-PUT /api/settings / WS hello|settings）
 *    锚定：REQ-UIAPI §2.2（权威字段/默认值）；REQ-WEB-071..078 为消费视图。
 *    web.ts 的 AppSettings 及子类型必须改为 re-export 本节（见 INTERFACE-MAP-PROTOCOL §4）。
 * ========================================================================== */

/** 单位制。@default 'imperial' @req REQ-UIAPI §2.2 */
export type Units = 'imperial' | 'metric';
/**
 * 主题模式。@default 'auto'
 * @req REQ-UIAPI-006
 */
export type ThemeMode = 'auto' | 'day' | 'night';
/**
 * 路线模式。@default 'fastest'
 * @req REQ-UIAPI-006
 */
export type RouteMode = 'fastest' | 'shortest' | 'smallRoads';
/**
 * 建议开关。@default 'ask'
 * @req REQ-UIAPI-006
 */
export type SuggestionMode = 'ask' | 'auto' | 'off';
/**
 * 语音输出通道。@default 'pc'
 * @req REQ-UIAPI-006
 */
export type VoiceOutput = 'pc' | 'device' | 'off';
/**
 * 地图/路由 DLC 范围。@default 'owned'
 * @req REQ-UIAPI-006
 */
export type MapDlcMode = 'owned' | 'all';
/**
 * 加油偏好。@default 'nearest'
 * @req REQ-UIAPI-006
 */
export type FuelPreference = 'nearest' | 'withRest';
/**
 * 休息偏好。@default 'any'
 * @req REQ-UIAPI-006
 */
export type RestPreference = 'any' | 'withFuel';
/** 布局键（设备类型 + 方向）。@req REQ-WEB-061 */
export type LayoutKey = 'phone-portrait' | 'phone-landscape' | 'tablet-portrait' | 'tablet-landscape';
/** 四区布局名。@req REQ-WEB-061 */
export type WidgetZone = 'quick' | 'cluster' | 'side' | 'dock';

/** 车辆控制 mix 名（28 个；'ctl:'+mix = widget id）。@req REQ-WEB-060 @req REQ-WEB-066 @req REQ-UIAPI-113 press 值子集 */
export type CarControlMix =
  | 'engine' | 'engineelect' | 'light' | 'hblight' | 'lblinker' | 'rblinker'
  | 'flasher4way' | 'wipers' | 'parkingbrake' | 'cruiectrl' | 'cruiectrlinc' | 'cruiectrldec'
  | 'horn' | 'beacon' | 'cabinlight' | 'parking_cams' | 'cam1' | 'cam2' | 'camcycle'
  | 'radiotoggle' | 'radioprev' | 'radionext' | 'radiodown' | 'radioup'
  | 'lwinopen' | 'rwinopen' | 'showmirrors' | 'screenshot';

/** 仪表类 widget id（8 个）。@req REQ-WEB-064 */
export type GaugeWidgetId = 'speed' | 'revs' | 'fuel' | 'rest' | 'damage' | 'clock' | 'limit' | 'telltales';
/** 卡片类 widget id（6 个）。@req REQ-WEB-065 */
export type CardWidgetId = 'trip' | 'restplan' | 'delivery' | 'events' | 'favs' | 'camera';
/** 普通按钮 id（10 个）。@req REQ-WEB-066 */
export type PlainButtonWidgetId =
  | 'stop:fuel' | 'stop:rest' | 'stop:service'
  | 'btn:favs' | 'btn:search' | 'btn:endroute' | 'btn:job' | 'btn:camera' | 'btn:theme' | 'btn:full';
/** 车辆控制 widget id（'ctl:' + CarControlMix）。@req REQ-WEB-066 */
export type ControlWidgetId = `ctl:${CarControlMix}`;
/** 全部 widget id（52 个）。@req REQ-WEB-060 */
export type WidgetId = GaugeWidgetId | CardWidgetId | PlainButtonWidgetId | ControlWidgetId;
/** 区域布局（zone→widget id 列表）。@req REQ-WEB-061 */
export type ZoneLayouts = Readonly<Partial<Record<WidgetZone, readonly WidgetId[]>>>;
/** 布局持久化结构（layoutKey→zone→widget id 列表）。@req REQ-WEB-067 @json map<string,map<string,string[]>> */
export type StoredLayouts = Readonly<Partial<Record<LayoutKey, ZoneLayouts>>>;

/** 加油设置。@req REQ-UIAPI §2.2 */
export interface FuelSettings {
  readonly enabled: boolean;
  /** @units % @default 25 */
  readonly thresholdPct: Percent;
  readonly prefer: FuelPreference;
}

/** 休息设置。@req REQ-UIAPI §2.2 */
export interface RestSettings {
  readonly enabled: boolean;
  /** @units game-minutes @default 60 */
  readonly thresholdMin: GameMinutes;
  readonly prefer: RestPreference;
  readonly planOnRoute: boolean;
  readonly useSpareTime: boolean;
  /** @units game-minutes @default 600 */
  readonly durationMin: GameMinutes;
}

/** 超速设置。@req REQ-UIAPI §2.2 */
export interface SpeedingSettings {
  readonly enabled: boolean;
  /** 超速容差。@units mph @default 5 */
  readonly toleranceMph: number;
}

/** 损伤设置。@req REQ-UIAPI §2.2 */
export interface DamageSettings {
  readonly enabled: boolean;
  /** @units % @default 10 */
  readonly thresholdPct: Percent;
}

/** Enter 动作提示设置。@req REQ-UIAPI §2.2 */
export interface ActionPromptSettings {
  readonly enabled: boolean;
}

/** 交付窗口设置。@req REQ-UIAPI §2.2 */
export interface DeliverySettings {
  /** 未录入窗口时的猜测小时数；0=不猜。@units h @default 5 */
  readonly windowHours: number;
}

/** 语音设置。@req REQ-UIAPI §2.2 */
export interface VoiceSettings {
  readonly output: VoiceOutput;
  readonly guidance: boolean;
  readonly stops: boolean;
  readonly suggestions: boolean;
  /** 语速 -10..10。@default 1 */
  readonly rate: number;
  /** @units % @default 90 */
  readonly volume: Percent;
  /** PC 语音名（空=最优可用）。@default '' */
  readonly pcVoice: string;
  /** 高速提前播报距离。@units m @default 2000 */
  readonly earlyM: Metres;
}

/** ETA 估算设置。@req REQ-UIAPI §2.2 */
export interface EtaSettings {
  /** @units game-minutes @default 15 */
  readonly fuelStopMin: GameMinutes;
  /** @units game-minutes @default 25 */
  readonly serviceStopMin: GameMinutes;
  /** @units game-minutes @default 0 */
  readonly pointStopMin: GameMinutes;
  /** 每个交通灯等待。@units s @default 15 */
  readonly lightWaitSec: Seconds;
  /** 每个停车标志等待。@units s @default 4 */
  readonly stopSignWaitSec: Seconds;
}

/** Junction 视图设置。@req REQ-WEB-051 */
export interface JunctionSettings {
  readonly autoZoom: boolean;
  /** @units s @default 15 */
  readonly leadSec: Seconds;
  readonly lanes: boolean;
  readonly vibrate: boolean;
}

/** 摄像头设置。@req REQ-WEB-080 */
export interface CameraSettings {
  readonly enabled: boolean;
  readonly autoOnReverse: boolean;
}

/** 完整设置对象（wire：settings.json / GET-PUT /api/settings / WS hello|settings）。@req REQ-UIAPI §2.2 @json AppSettings */
export interface AppSettings {
  readonly units: Units;
  readonly theme: ThemeMode;
  readonly routeMode: RouteMode;
  readonly autoRouteJob: boolean;
  readonly suggestions: SuggestionMode;
  readonly fuel: FuelSettings;
  readonly rest: RestSettings;
  readonly speeding: SpeedingSettings;
  readonly damage: DamageSettings;
  readonly actionPrompt: ActionPromptSettings;
  readonly keepAwake: boolean;
  readonly delivery: DeliverySettings;
  readonly voice: VoiceSettings;
  readonly mapDlc: MapDlcMode;
  readonly eta: EtaSettings;
  readonly junction: JunctionSettings;
  readonly camera: CameraSettings;
  readonly layouts: StoredLayouts;
  /** null=显示全部 12 项警告灯。@req REQ-WEB-068 */
  readonly telltales: readonly string[] | null;
  readonly telltalesHideOff: boolean;
  /** dock 区车辆控制 mix 名列表（默认 12 项，见 DEFAULT_SETTINGS）。@req REQ-WEB-061 */
  readonly buttons: readonly CarControlMix[];
}

/** 深可选 patch（PUT /api/settings 的请求体；服务端深合并）。@req REQ-UIAPI-006 */
export type DeepPartial<T> = { readonly [K in keyof T]?: T[K] extends object ? DeepPartial<T[K]> : T[K] };
/** settings patch（PUT /api/settings body）。@req REQ-UIAPI-006 */
export type SettingsPatch = DeepPartial<AppSettings>;

/** settings 路径（顶层/嵌套 path 查询，如 'fuel.thresholdPct'）。@req REQ-WEB-071 */
export type SettingsPath = string;

/**
 * 默认设置（wire 首启动/服务端 DEFAULT_SETTINGS；P4 DefaultSettings() 必须逐字段相等）。
 * 与 server.ts DEFAULT_SETTINGS 完全一致（REQ-UIAPI §2.2 已定稿）。
 * @req REQ-UIAPI-006
 */
export declare const DEFAULT_SETTINGS: AppSettings;

/* ==========================================================================
 * 5. Dashboard 遥测/导航视图模型（WS state/pos/route/suggestion 负载）
 *    锚定：REQ-UIAPI §2.4（state 字段表）、§2.5（route）、§2.6（suggestion）、
 *          REQ-TEL §2.7（字段来源/单位）、REQ-NAV §2.7（nav 字段）、REQ-BUG-2（posBearing）。
 *    web.ts 的同名类型必须改为 re-export 本节。
 * ========================================================================== */

/**
 * 遥测 channel 值（开放集合：number/boolean/string/null；对象/数组按 channel 语义，客户端只读已知键）。
 * @req REQ-UIAPI-103
 */
export type ChannelValue = number | boolean | string | null;

/** channel 容器（键开放；客户端必须容忍未知键与缺失键）。@req REQ-UIAPI-103 @req REQ-TEL-055（§2.7 字段来源） §2.7 */
export type TelemetryChannels = Readonly<Record<string, ChannelValue | undefined>>;

/** 车辆限制（cfg.truck 子集；客户端只用 rpm.limit）。@req REQ-UIAPI-103 @req REQ-TEL-055（§2.7 字段来源） §2.3 */
export interface TruckLimits {
  /** @units rpm */
  readonly 'rpm.limit'?: number;
  readonly [key: string]: JsonValue | undefined;
}

/** 时区偏移（本地时间 = 游戏分钟 + shift）。@req REQ-UIAPI-103 @req REQ-NAV-034 */
export interface TimeZoneInfo {
  /** @units minutes */
  readonly shift: number;
  /** 缩写（PT/MT/CT/ET）。@optional */
  readonly abbr?: string;
}

/**
 * 游戏信息（客户端未消费；对齐 WS schema）。@pending P3：字段语义由 REQ-TEL/REQ-UIAPI-124 TBD 定稿。
 * @req REQ-TEL-055
 */
export interface GameInfo {
  readonly [key: string]: JsonValue;
}

/** 工作信息（state.job）。@req REQ-UIAPI §2.4、REQ-TEL-032 */
export interface JobInfo {
  readonly cargo: string;
  readonly from: string;
  readonly to: string;
  /** @units money */
  readonly income: number;
  /** @units km */
  readonly plannedKm: number;
  /** @units % @optional */
  readonly cargoDamage?: Percent;
  /** @units kg @optional */
  readonly cargoMass?: number;
}

/** 交付时间/窗口（state.timing）。@req REQ-UIAPI §2.4、REQ-TEL-033 @json timing */
export interface DeliveryTiming {
  /** @units game-minutes */
  readonly now: GameMinutes;
  /** @units game-minutes */
  readonly due: GameMinutes;
  /** 负值=已超时。@units game-minutes */
  readonly dueIn: GameMinutes;
  /** @units game-minutes @optional */
  readonly eta?: GameMinutes | null;
  /** 'game'=游戏 GPS，'dashlink'=自有计划。@optional */
  readonly etaSource?: string;
  /** 窗口开始（用户输入/猜测）。@units game-minutes @optional */
  readonly earliest?: GameMinutes | null;
  /** earliest 是否为 windowHours 猜测。@optional */
  readonly earliestGuessed?: boolean;
  /** 富余时间（负=迟到）。@units game-minutes @optional */
  readonly spare?: GameMinutes | null;
  /** 提前到达量。@units game-minutes @optional */
  readonly early?: GameMinutes | null;
  /** 目的地/本地时区。@optional */
  readonly tz?: {
    readonly here?: TimeZoneInfo;
    readonly dest?: TimeZoneInfo;
  };
}

/** 计划中的一站（state.plan.stops）。@req REQ-NAV-033 @req REQ-UIAPI-103 §2.4 */
export interface TripPlanStop {
  readonly kind: StopKind;
  readonly name: string;
  /** 1-based 顺序号。 */
  readonly n: number;
  /** 到达（自 now 起）。@units game-minutes */
  readonly arriveMin: GameMinutes;
  /** 停留。@units game-minutes */
  readonly stayMin: GameMinutes;
}

/** 行程计划（state.plan）。@req REQ-NAV-033 @req REQ-UIAPI-103 §2.4 */
export interface TripPlan {
  readonly stops: readonly TripPlanStop[];
  /** @units game-minutes */
  readonly driveMin: GameMinutes;
  /** @units game-minutes */
  readonly waitMin: GameMinutes;
  /** @units game-minutes */
  readonly stopMin: GameMinutes;
  readonly lights: number;
  readonly signs: number;
}

/** 交付进度（state.jobProgress）。@req REQ-TEL-035 */
export interface JobProgress {
  /** 0..1。 */
  readonly value: Fraction;
  /** 剩余。@units m（game metre） */
  readonly leftM: GameMeters;
  /** 计划总里程。@units m（game metre） */
  readonly plannedM: GameMeters;
}

/** 休息计划类型。@req REQ-NAV-036 */
export type RestPlanType = 'required' | 'spare' | 'wait';

/** 休息计划（state.restPlan）。@req REQ-NAV-036 @req REQ-SUG-040 */
export interface RestPlan {
  readonly type: RestPlanType | string;
  readonly name: string;
  /** @units game-minutes */
  readonly etaMin: GameMinutes;
  readonly detail: string;
  /** 休息点经纬度。 */
  readonly lngLat: LngLat;
}

/** 停靠点类别（route.stops/here.kind 兼容开放集合）。@req REQ-NAV-031 @req REQ-UIAPI-105 §2.5 */
export type StopKind = 'job' | 'fuel' | 'rest' | 'service' | 'favourite' | 'point' | string;

/** 路线停靠点（route.stops 元素）。@req REQ-UIAPI §2.5 */
export interface RouteStop {
  readonly id: Id;
  readonly kind: StopKind;
  readonly name: string;
  readonly lngLat: LngLat;
  /** 1-based 顺序号。 */
  readonly n: number;
  /** 是否最终目的地。 */
  readonly final: boolean;
}

/** 车道（junction view）。@req REQ-NAV-038 @req REQ-UIAPI-105 */
export interface LaneInfo {
  /** BranchType 列表（数字；21..28 环岛）。 */
  readonly branches: readonly number[];
  /** 应走的 branch。@optional */
  readonly active?: number;
}

/** 路线步骤（nav.next/after）。@req REQ-NAV-031 @req REQ-UIAPI-105-105 */
export interface RouteStep {
  /** 方向编码（数字或数字字符串）。 */
  readonly direction: number | string;
  /** 环岛出口号。@optional */
  readonly exit?: number;
  /** banner 文本。@optional */
  readonly banner?: string;
  /** 到 maneuver 距离。@units m @pending P3：REQ-UIAPI §7-3 单位定稿（app-server 收尾后回填）@optional */
  readonly distance?: Metres;
  /** 本步时长。@units s @optional */
  readonly duration?: Seconds;
  /** maneuver 位置。@optional */
  readonly lngLat?: LngLat;
  /** 车道。@optional */
  readonly lanes?: readonly LaneInfo[];
}

/** 路线（WS route 消息/route 视图）。@req REQ-UIAPI-105 @json route */
export interface RouteViewModel {
  readonly destination: RouteStop;
  readonly stops: readonly RouteStop[];
  readonly hasJob: boolean;
  readonly finalIsJob: boolean;
  /** 折线（导航精确线）。 */
  readonly line: readonly LngLat[];
  /** 总距离。@units m（game metre） */
  readonly distance: GameMeters;
  /** 总时长。@units s（game second） */
  readonly duration: Seconds;
  readonly steps: readonly RouteStep[];
}

/** 导航状态（state.nav；null=无路线）。@req REQ-NAV-031 @req REQ-UIAPI-105 §2.4 */
export interface NavState {
  /** 当前 maneuver。@optional */
  readonly next?: RouteStep | null;
  /** 下一个 maneuver。@optional */
  readonly after?: RouteStep | null;
  readonly nextIndex: number;
  /** 到下一 maneuver。@units m（physical metre） */
  readonly toNext: PhysicalMeters;
  readonly offRoute: boolean;
  /** @units m（game metre） */
  readonly remaining: GameMeters;
  /** @units s（game second） */
  readonly eta: Seconds;
  /** 0..1。@optional */
  readonly progress?: Fraction;
  /** 最近路线点索引。@optional */
  readonly progressIndex?: number;
}

/** Enter 动作提示地点（state.here）。@req REQ-UIAPI §2.4、REQ-SUG-052 */
export interface PlaceInfo {
  readonly kind: 'company' | 'service' | 'fuel' | 'rest' | string;
  readonly name: string;
  /** 动作文案（Deliver cargo/Load cargo/Company/Refuel/Repair/Sleep）。 */
  readonly action: string;
  readonly needEngineOff: boolean;
  readonly engineOn: boolean;
  /** 是否与当前 job 装/卸点相关。@optional */
  readonly jobPlace?: boolean;
}

/** 车辆损坏（state.damage）。@req REQ-TEL-031 */
export interface DamageInfo {
  /** 部件名→损坏百分比（1 位小数）。 */
  readonly parts: Readonly<Record<string, Percent>>;
  readonly worst: string;
  /** @units % */
  readonly max: Percent;
}

/** 遥测事件（state.events 元素）。@req REQ-PLUG §2.5、REQ-UIAPI-103 */
export interface TelemetryEvent {
  readonly id: string;
  /** 事件属性（revenue/fine.amount 等）。@optional */
  readonly attr?: Readonly<Record<string, JsonValue>>;
  /** 单调毫秒时间戳（插件 now_ms；非游戏时间）。@optional */
  readonly time?: number;
}

/**
 * 仪表盘状态快照（WS state 负载；字段表以 REQ-UIAPI §2.4 为准）。@json state
 * @req REQ-UIAPI-103
 */
export interface DashboardState {
  readonly connected: boolean;
  readonly paused: boolean;
  /** 插件 state.game 原文；首帧前按缺省省略（P2 决策：缺省=非 null，客户端按可选处理）。 */
  readonly game?: string;
  /** null=无位置。 */
  readonly lngLat: LngLat | null;
  readonly ch: TelemetryChannels;
  /** 真北 bearing（ADR-006/REQ-UIAPI-120）：= gridHeading + γ，γ=n·(lng−lng0)°（ATS n=0.6304776973154274、lng0=−96；ETS2 n=0.785270637178798、lng0=15），2 位小数；无位置时**省略字段**（不输出 null）。@units deg @optional */
  readonly posBearing?: Degrees;
  /** 车辆限制。@optional */
  readonly truck?: TruckLimits;
  readonly job: JobInfo | null;
  readonly timing: DeliveryTiming | null;
  readonly here: PlaceInfo | null;
  /** @units % */
  readonly fuelPct: Percent | null;
  readonly damage: DamageInfo | null;
  readonly plan: TripPlan | null;
  readonly jobProgress: JobProgress | null;
  readonly restPlan: RestPlan | null;
  readonly events: readonly TelemetryEvent[];
  readonly clockTz: TimeZoneInfo | null;
  /** null=无路线。 */
  readonly nav: NavState | null;
}

/** 位置流消息负载（WS pos）。@req REQ-UIAPI-104（另见 REQ-BUG-2-03：bearing） @json pos */
export interface PositionMessage {
  /** 经纬度。 */
  readonly p: LngLat;
  /** 真北 bearing（ADR-006）：= gridHeading + γ，γ=n·(lng−lng0)°（ATS n=0.6304776973154274、lng0=−96；ETS2 n=0.785270637178798、lng0=15），[0,360)，2 位小数。@units deg */
  readonly b: Degrees;
  /** 插件原始格网 heading 0..1（旧语义，ADR-006 保留不改）。 */
  readonly h: number;
  /** @units m/s */
  readonly v: Mps;
}

/** 建议站点（wire；detour 单位=game second）。@req REQ-UIAPI §2.6、REQ-SUG-024 */
export interface SuggestionStop {
  readonly name: string;
  readonly lngLat: LngLat;
  readonly facilities: readonly FacilityIcon[];
  /** @units m（game metre） */
  readonly distance: GameMeters;
  /** @units s（game second） */
  readonly duration: Seconds;
  /** 相对路线绕行（Q5 决策：game second，= physical×MAP_SCALE；与 REQ-SUG-024 一致，客户端按秒与 90 阈值比较）。@units s @optional */
  readonly detour?: Seconds;
  readonly detail?: string;
}

/** 建议（wire；nodeUid 已剥离）。@req REQ-UIAPI-106 @req REQ-SUG-020 */
export interface Suggestion {
  readonly kind: SuggestionKind;
  readonly reason: string;
  readonly stop: SuggestionStop;
}

/** POST /api/suggest 响应（= suggestion.stop）。@req REQ-UIAPI-022 */
export type SuggestedStop = SuggestionStop;

/** 建议类别（开放集合）。@req REQ-SUG-020 */
export type SuggestionKind = 'fuel' | 'rest' | 'service' | string;

/** 设施图标键（开放集合；MAP 权威）。@req REQ-MAP §3.6 */
export type FacilityIcon = 'gas_ico' | 'parking_ico' | 'service_ico' | 'garage_large_ico' | string;

/* ==========================================================================
 * 6. Dashboard WebSocket 消息（REQ-UIAPI §2.7/§2.8）
 *    web.ts 的 Ws* 消息与 ClientProtocol 消息联合必须 re-export 本节。
 * ========================================================================== */

/** WS 服务端消息：hello（每连接首帧）。@req REQ-UIAPI-102 @json hello */
export interface WsHelloMessage {
  readonly type: 'hello';
  /** Q2 决策（P2）：可选协议版本（WireVersion，如 '1.0'）；缺失=旧客户端/未知版本（前向兼容）。当前实现暂不发，P3/TBD-PROTOCOL-024a 启用并协商。 */
  readonly protocolVersion?: WireVersion;
  readonly settings: AppSettings;
  readonly route: RouteViewModel | null;
  readonly suggestion: Suggestion | null;
}

/** WS 服务端消息：state（10 Hz）。@req REQ-UIAPI-103 @json state */
export interface WsStateMessage extends DashboardState {
  readonly type: 'state';
}

/** WS 服务端消息：pos（插件帧驱动，去重）。@req REQ-UIAPI-104 @json pos */
export interface WsPosMessage extends PositionMessage {
  readonly type: 'pos';
}

/** WS 服务端消息：refuel（开始/结束）。@req REQ-UIAPI-112 @json refuel */
export interface WsRefuelMessage {
  readonly type: 'refuel';
  readonly active: boolean;
  /** 完成时油量。@units % @optional */
  readonly pct?: Percent;
}

/** WS 服务端消息：route。@req REQ-UIAPI-105 @json route */
export interface WsRouteMessage {
  readonly type: 'route';
  readonly route: RouteViewModel | null;
}

/** WS 服务端消息：suggestion。@req REQ-UIAPI-106 @json suggestion */
export interface WsSuggestionMessage {
  readonly type: 'suggestion';
  readonly suggestion: Suggestion | null;
}

/** WS 服务端消息：settings（多设备广播）。@req REQ-UIAPI-107 @json settings */
export interface WsSettingsMessage {
  readonly type: 'settings';
  readonly settings: AppSettings;
}

/** WS 服务端消息：arrived。@req REQ-UIAPI-108 @json arrived */
export interface WsArrivedMessage {
  readonly type: 'arrived';
  readonly name: string;
  /** true=中途站；缺省=最终到达。@optional */
  readonly stop?: boolean;
}

/** WS 服务端消息：notice（通用文本提示）。@req REQ-UIAPI-109 @json notice */
export interface WsNoticeMessage {
  readonly type: 'notice';
  readonly text: string;
}

/** WS 服务端消息：mapdata（地图数据重建）。@req REQ-UIAPI-110 @json mapdata */
export interface WsMapDataMessage {
  readonly type: 'mapdata';
}

/** WS 服务端消息：say（设备端朗读）。@req REQ-UIAPI-111 @json say */
export interface WsSayMessage {
  readonly type: 'say';
  readonly text: string;
  readonly urgent?: boolean;
  /** 语速 -10..10。@optional */
  readonly rate?: number;
  /** 音量 0..100。@optional */
  readonly volume?: Percent;
}

/** WS 服务端消息联合（11 类 + 未知忽略）。@req REQ-UIAPI §2.7 @go WsServerMessage */
export type WsServerMessage =
  | WsHelloMessage
  | WsStateMessage
  | WsPosMessage
  | WsRefuelMessage
  | WsRouteMessage
  | WsSuggestionMessage
  | WsSettingsMessage
  | WsArrivedMessage
  | WsNoticeMessage
  | WsMapDataMessage
  | WsSayMessage;

/** WS 客户端消息：press（可带 hold；服务端 clamp 0..6000）。@req REQ-UIAPI-113 @json press */
export interface WsPressMessage {
  readonly press: string;
  /** @units ms（<=6000）@optional */
  readonly hold?: number;
}

/** WS 客户端消息：action（engine/refuel）。@req REQ-UIAPI-114 @req REQ-UIAPI-115 @json action */
export interface WsActionMessage {
  readonly action: 'engine' | 'refuel';
  readonly want?: 'on' | 'off';
}

/** WS 客户端消息联合（无 ack/重传）。@req REQ-UIAPI-113..115 @go WsClientMessage */
export type WsClientMessage = WsPressMessage | WsActionMessage;

/**
 * WS 消息总联合（服务端+客户端；供消息解析/构建辅助使用）。
 * @req REQ-UIAPI-116
 */
export type WsMessage = WsServerMessage | WsClientMessage;
/* ==========================================================================
 * 7. HTTP API 负载模型（REQ-UIAPI §4.1，/api/* 与静态资源的 JSON 契约）
 *    web.ts 的 MapMeta/ConnectInfo/MapDlcInfo/SearchResult/Favourite/CityLabel 等
 *    必须改为 re-export 本节（见 INTERFACE-MAP-PROTOCOL §4）。
 * ========================================================================== */

/** 常用 API 路径（服务端路由/客户端调用共用的字符串权威；Go: const 组）。@req REQ-UIAPI §4 */
export declare const API_PATHS: Readonly<{
  readonly meta: '/api/meta';
  readonly connect: '/api/connect';
  readonly cities: '/api/cities';
  readonly search: '/api/search';
  readonly route: '/api/route';
  readonly routeJob: '/api/route/job';
  readonly routeStop: '/api/route/stop';
  readonly favourites: '/api/favourites';
  readonly settings: '/api/settings';
  readonly suggest: '/api/suggest';
  readonly suggestionAccept: '/api/suggestion/accept';
  readonly suggestionDismiss: '/api/suggestion/dismiss';
  readonly jobEarliest: '/api/job/earliest';
  readonly mapDlc: '/api/mapdlc';
  readonly voices: '/api/voices';
  readonly voiceTest: '/api/voice/test';
  readonly qr: '/api/qr.svg';
}>;

/** GET /api/meta 响应（地图范围与比例常量）。@req REQ-UIAPI-001 @go MapMeta */
export interface MapMeta {
  /** 地图范围 [minLng, minLat, maxLng, maxLat]。 */
  readonly bounds: readonly [number, number, number, number];
  /** 地图米/游戏米（LCC 投影实测）。 */
  readonly mapMPerGameM: number;
  /** 车道宽（游戏米）。@units m */
  readonly laneM: number;
}

/** GET /api/connect 响应。@req REQ-UIAPI-002 */
export interface ConnectInfo {
  /** 本机局域网地址列表（首个用于展示/二维码）。 */
  readonly urls: readonly string[];
  /** 插件是否已连接（WS open）。 */
  readonly plugin: boolean;
}

/** GET /api/cities 元素。@req REQ-UIAPI-004 */
export interface CityLabel {
  readonly name: string;
  /** 规模等级（1 最大；<=3 major，<=6 中，其余小）。 */
  readonly rank: number;
  readonly lngLat: LngLat;
  /** 首都标记。@optional */
  readonly capital?: number;
}

/** GET /api/search?q= 元素。@req REQ-UIAPI-013 */
export interface SearchResult {
  readonly kind: 'city' | 'company' | 'favourite' | string;
  readonly name: string;
  /** 补充说明。@optional */
  readonly detail?: string;
  readonly lngLat: LngLat;
}

/** 收藏项（GET /api/favourites 元素）。@req REQ-UIAPI-010 */
export interface Favourite {
  readonly id: Id;
  readonly name: string;
  readonly lngLat: LngLat;
}

/** POST /api/favourites 请求体。@req REQ-UIAPI-011 */
export interface FavouriteCreateRequest {
  /** 缺省 'Favourite'；服务端截断 60 字符。@optional */
  readonly name?: string;
  readonly lngLat: LngLat;
}

/** GET/POST/DELETE /api/favourites 响应。@req REQ-UIAPI-010..012 */
export type FavouritesResponse = readonly Favourite[];

/** PUT /api/settings 请求体（深合并 patch）。@req REQ-UIAPI-006 */
export type SettingsPutRequest = SettingsPatch;
/** GET /api/settings 响应（demo）。@req REQ-UIAPI-005 */
export type SettingsResponse = AppSettings;

/** 路线选取点（POST /api/route 的 lngLat/name）。@req REQ-UIAPI-016 */
export interface PickedPoint {
  readonly lngLat: LngLat;
  readonly name: string;
  /** 目的地类别（point/favourite/...）。@optional */
  readonly kind?: StopKind;
}

/** POST /api/route 的 mode（add=追加；replace=替换）。@req REQ-UIAPI-016 */
export type RouteRequestMode = 'add' | 'replace';

/** POST /api/route 请求体。@req REQ-UIAPI-016 */
export interface RouteRequest {
  readonly lngLat: LngLat;
  readonly name: string;
  /** @optional */
  readonly kind?: StopKind;
  /** @optional @default 'replace' */
  readonly mode?: RouteRequestMode;
}

/** 路线响应（POST /api/route*、DELETE /api/route*；null=无路线）。@req REQ-UIAPI-016..019 */
export type RouteResponse = RouteViewModel | null;

/** PUT /api/job/earliest 请求体。@req REQ-UIAPI-014 */
export interface JobEarliestRequest {
  /** null=清除手动窗口。@units game-minutes */
  readonly earliest: GameMinutes | null;
}

/** PUT /api/job/earliest 响应。@req REQ-UIAPI-014 */
export interface JobEarliestResponse {
  /** @units game-minutes */
  readonly earliest: GameMinutes | null;
}

/** GET /api/mapdlc 响应。@req REQ-UIAPI-007 */
export interface MapDlcInfo {
  /** 已拥有州名列表。 */
  readonly owned: readonly string[];
  /** 是否从游戏日志读取成功。 */
  readonly detected: boolean;
  /** 当前 mapDlc 设置回显。@optional */
  readonly mode?: MapDlcMode;
}

/** GET /api/voices 响应（Piper/系统混合列表）。@pending P3：格式/元素 schema 由 REQ-PLAT §7-9 定稿。@req REQ-UIAPI-008 */
export type VoicesResponse = readonly string[];

/** POST /api/suggest 请求体。@req REQ-UIAPI-022 */
export interface SuggestRequest {
  readonly kind: SuggestionKind;
}

/**
 * POST /api/suggestion/accept|dismiss 响应（空对象）。
 * @req REQ-UIAPI-022
 */
export type EmptyJsonResponse = Readonly<Record<string, never>>;

/** 统一业务错误响应（= ErrorEnvelope；web.ts 的 ApiErrorResponse 改为本别名）。@req REQ-UIAPI-027 */
export type ApiErrorResponse = ErrorEnvelope;

/* ==========================================================================
 * 8. 插件线协议（REQ-PLUG §2.3/§2.5/§2.6/§2.7；plugin.ts owner 后续 re-export）
 *    /state JSON、/ws state 帧、press 命令、端点/频率/上限常量。
 * ========================================================================== */

/**
 * 插件 config 值（/state cfg 的 JSON 值：字符串/数值/布尔/对象/数组/null）。
 * @req REQ-PLUG-024
 */
export type PluginConfigValueJson = JsonValue;

/**
 * 插件 config 对象（cfg.<id>：键值属性；id 如 truck/job/car_job/substances）。
 * @req REQ-PLUG-024
 */
export type PluginConfigurationJson = Readonly<Record<string, PluginConfigValueJson>>;

/**
 * 全部 config 集合（cfg：configuration id → 属性表）。
 * @req REQ-PLUG-024
 */
export type PluginConfigurationsJson = Readonly<Record<string, PluginConfigurationJson>>;

/**
 * 插件 channel 值（/state ch 的 JSON 值：number/boolean/字符串/对象（placement）/数组（fvec）/null）。
 * @req REQ-PLUG-024
 */
export type PluginChannelValueJson = JsonValue;

/**
 * 全部 channel（ch：channel 名 → 值；只含有值的 channel）。
 * @req REQ-PLUG-024
 */
export type PluginChannelsJson = Readonly<Record<string, PluginChannelValueJson>>;

/** 插件事件（/state events 元素；REQ-PLUG §2.5.4）。@req REQ-PLUG-026 @json {id,time,attr} */
export interface PluginGameplayEventJson {
  /** 事件类型（如 job.delivered）。 */
  readonly id: string;
  /** 单调毫秒时间戳（非游戏时间/非 UTC）。@units ms */
  readonly time: number;
  /** 事件属性（金额/违规等；可缺省为空）。@optional */
  readonly attr?: PluginConfigurationJson;
}

/** /state 完整 JSON（GET /state 与 /ws 推流帧）。@req REQ-PLUG-027 @req REQ-PLUG-028 @json state */
export interface PluginStateJson {
  /** 形如 'ats 1.8'（game_id 空格 major.minor）；init 前为 ''（首帧可能省略）。@optional */
  readonly game?: string;
  readonly paused?: boolean;
  /** 只含有值的 channel。 */
  readonly ch: PluginChannelsJson;
  /** config 集合。 */
  readonly cfg: PluginConfigurationsJson;
  /** 最近事件（上限 20；按到达顺序）。 */
  readonly events: readonly PluginGameplayEventJson[];
}

/** 1 Hz snapshot 日志 JSON（plugin.log 用；无 cfg/events）。@req REQ-PLUG-030 */
export interface PluginSnapshotJson {
  readonly game?: string;
  readonly paused?: boolean;
  readonly ch: PluginChannelsJson;
}

/** 插件入站 press 命令（服务端→插件 WS 文本帧）。@req REQ-PLUG-081 @req REQ-UIAPI-113 @json {press,hold?} */
export interface PressCommand {
  /** 输入 mix 名（53 个合法值的字符串；插件侧校验）。 */
  readonly press: string;
  /** 按住毫秒（0..6000；缺省=点击 120 ms 默认语义）。@units ms @optional */
  readonly hold?: number;
}

/**
 * 插件 WS 帧（服务端→插件只发该消息；插件→服务端发 PluginStateJson）。
 * @req REQ-PLUG-081
 */
export type PluginWsClientMessage = PressCommand;
/**
 * 插件→服务端帧。
 * @req REQ-PLUG-081
 */
export type PluginWsServerMessage = PluginStateJson;

/** 插件协议端点常量。@req REQ-PLUG §2.6 */
export declare const PLUGIN_ENDPOINTS: Readonly<{
  /** 固定 host。 */
  readonly host: '127.0.0.1';
  /** 固定端口。 */
  readonly port: 25555;
  /** HTTP /state 完整 URL。 */
  readonly stateUrl: 'http://127.0.0.1:25555/state';
  /** WS URL（server 连接用）。 */
  readonly wsUrl: 'ws://127.0.0.1:25555/ws';
  /** WS 路径。 */
  readonly wsPath: '/ws';
  /** HTTP /state 路径。 */
  readonly statePath: '/state';
}>;

/**
 * 插件 WS 契约（握手/帧/频率/重连；REQ-PLUG §2.5/§2.7 + REQ-TEL §2.5）。
 * @req REQ-PLUG-031
 */
export declare const PLUGIN_WS_CONTRACT: Readonly<{
  /** 握手子集（未校验 Upgrade；仅 accept key）。 */
  readonly handshake: 'rfc6455-subset';
  /** 入站（服务端→插件）文本帧；插件不处理分片。 */
  readonly clientFrames: 'text-json';
  /** 出站（插件→服务端）文本帧；约 60 Hz 全量 state。 */
  readonly serverFrames: 'text-json';
  /** 应用层心跳：无。 */
  readonly heartbeat: 'none';
  /** 推流间隔。@units ms */
  readonly pushIntervalMs: 16;
  /** snapshot 日志间隔。@units ms */
  readonly snapshotIntervalMs: 1000;
  /** server 重连延迟（固定，无退避）。@units ms */
  readonly reconnectDelayMs: 2000;
  /** 入站帧最大 payload。@units bytes */
  readonly inboundMaxPayloadBytes: 4096;
  /** 出站 64-bit 长度阈值。@units bytes */
  readonly outbound64BitThresholdBytes: 65536;
  /** 单帧首部最大字节（含扩展长度）。@units bytes */
  readonly maxHeaderBytes: 14;
}>;

/* ==========================================================================
 * 9. 序列化/上限/频率契约（跨 HTTP/WS 的统一常量；Go: const 组）
 * ========================================================================== */

/**
 * 线协议上限（声明契约；P1 实现未强制处见 INTERFACE-MAP-PROTOCOL §5/§11 的 P3 TBD）。
 * Q3 决策（P2）：dashboard HTTP JSON 请求体上限固定为 64 KiB（对外契约）；P1 server.ts
 * readBody 尚未强制，P3 实现并加 TBD-PROTOCOL-023a 边界测试（超限 413）。
 * @req REQ-UIAPI §2.1（请求体）、REQ-UIAPI-113（hold）、REQ-PLUG §1.1（插件上限）
 */
export declare const PROTOCOL_LIMITS: Readonly<{
  /** dashboard HTTP JSON 请求体上限（Q3 决策：64 KiB 硬上限；P3 强制 + 413 测试 TBD-PROTOCOL-023a）。@units bytes */
  readonly httpJsonBodyMaxBytes: 65536;
  /** 通用 HTTP 请求头上限（launcher setup server 声明；未在源码强制）。@units bytes */
  readonly httpRequestHeaderMaxBytes: 8192;
  /** dashboard/插件 press hold 上限。@units ms */
  readonly pressHoldMaxMs: 6000;
  /** 插件默认 click hold。@units ms */
  readonly pressClickHoldMs: 120;
  /** 插件入站帧上限。@units bytes */
  readonly pluginWsInboundMaxBytes: 4096;
  /** 插件出站 64-bit 长度阈值。@units bytes */
  readonly pluginFrame64BitThresholdBytes: 65536;
  /** dashboard state 周期。@units ms */
  readonly dashboardStateIntervalMs: 100;
  /** dashboard 客户端重连延迟。@units ms */
  readonly dashboardReconnectDelayMs: 1500;
  /** server 插件重连延迟。@units ms */
  readonly pluginReconnectDelayMs: 2000;
  /** 插件固定端口。@units tcp-port */
  readonly pluginPort: 25555;
}>;

/** JSON 线编码契约（所有 HTTP/WS 消息）。@req REQ-UIAPI §2.1/§2.7 */
export declare const JSON_WIRE_CONTRACT: Readonly<{
  /** UTF-8 文本。 */
  readonly encoding: 'utf-8';
  /** 紧凑 JSON（无多余空白）。 */
  readonly whitespace: 'none';
  /** bigint 防御性编码（JSON replacer 转 16 进制字符串；当前对外 payload 无 bigint）。 */
  readonly bigintEncoding: 'hex-string';
  /** NaN/Infinity 非法（实现不得产生）。 */
  readonly nonFiniteNumbers: 'rejected';
  /** WS 仅文本帧。 */
  readonly wsFrames: 'text-only';
  /** 消息按 send 顺序（单线程）。 */
  readonly ordering: 'send-order';
  /** 未知 type/字段忽略（前向兼容）。 */
  readonly unknownFields: 'ignore';
}>;

/**
 * 消息频率/触发契约（P3 测试的时序基线；波形常量见 DASHBOARD_PROTOCOL/PLUGIN_WS_CONTRACT）。
 * @req REQ-UIAPI-116
 */
export declare const MESSAGE_FREQUENCY_CONTRACT: Readonly<{
  /** hello：每连接 1 次，首帧。 */
  readonly hello: 'once-per-connection-first';
  /** state：定时器 10 Hz。 */
  readonly state: '10hz-timer';
  /** pos：插件帧驱动（约 60 Hz），位置/朝向去重后发送。 */
  readonly pos: 'per-plugin-frame-deduped';
  /** route/suggestion/settings/arrived/notice/mapdata/say/refuel：事件即时。 */
  readonly events: 'immediate';
  /** 无 ack/重传/心跳。 */
  readonly reliability: 'no-ack-no-retransmit';
}>;

/* ==========================================================================
 * 10. Go 机械翻译约定（P4）
 * ========================================================================== */

/**
 * Go 翻译规则（与 INTERFACE-MAP-PROTOCOL.md §7 一致）：
 *
 *   TS 形式                                 Go 形式
 *   --------------------------------------  --------------------------------------------
 *   type X = 'a' | 'b'                      type X string; const (XA X = "a"; XB X = "b")
 *   interface X { readonly f: T }           type X struct { F T ... }（字段顺序=声明顺序）
 *   T | null                                *T；null 与零值语义不同时用 (T, bool) 或指针
 *   readonly T[]                            []T（调用方只读约定）
 *   Record<K,V>                             map[K]V（键开放时 map[string]V）
 *   Uint8Array (Bytes)                      []byte
 *   number + @units                         float64（角度/米/mps/百分比）或 int64（毫秒/游戏分钟）
 *   联合消息（WsServerMessage 等）           sealed interface + 具体 struct；先解 type 再分派
 *   interface 方法（handler 等）             func 类型或 interface；async → (T, error)
 *   常量表（DEFAULT_SETTINGS 等）            var DefaultSettings = X{...}（逐字段相等测试）
 *
 * 导出名与 @go 一致；JSON tag 取 @json 或 camelCase 字段名；omitempty 仅 @optional 字段。
 * 禁止在 Go 侧合并/拆分 struct（逐文件一一对应）；新增字段必须先改本文件与 REQ-UIAPI。
 *
 * P3/P5 验收：P3 clean-room 测试必须覆盖 WebSocket 文本帧黄金样例（hello/state/pos 各 1）、
 * 插件 /state 黄金 JSON（REQ-PLUG §2.7 样例）、HTTP 错误体 {error}、press hold clamp、
 * 未知 type 忽略、64-bit 帧与 4 KiB 入站边界。
 */
