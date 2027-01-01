export namespace agent {
	
	export class Attachment {
	    name: string;
	    mime: string;
	    dataUrl: string;
	    text: string;
	    isImage: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Attachment(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.mime = source["mime"];
	        this.dataUrl = source["dataUrl"];
	        this.text = source["text"];
	        this.isImage = source["isImage"];
	    }
	}

}

export namespace chatstore {
	
	export class ArchivedChat {
	    id: string;
	    project: string;
	    projectName: string;
	    title: string;
	    // Go type: time
	    archivedAt: any;
	    itemsJson: string;
	    history?: llm.Message[];
	    messageCount?: number;
	    fileName?: string;
	
	    static createFrom(source: any = {}) {
	        return new ArchivedChat(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.project = source["project"];
	        this.projectName = source["projectName"];
	        this.title = source["title"];
	        this.archivedAt = this.convertValues(source["archivedAt"], null);
	        this.itemsJson = source["itemsJson"];
	        this.history = this.convertValues(source["history"], llm.Message);
	        this.messageCount = source["messageCount"];
	        this.fileName = source["fileName"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Session {
	    id: string;
	    title: string;
	    itemsJson: string;
	    history: llm.Message[];
	    // Go type: time
	    updatedAt: any;
	    model?: string;
	    providerId?: string;
	    costUsd?: number;
	    inputTokens?: number;
	    outputTokens?: number;
	    deepseekCostUsd?: number;
	    deepseekInputTokens?: number;
	    deepseekOutputTokens?: number;
	    deepseekCacheHitTokens?: number;
	    deepseekCacheMissTokens?: number;
	    zaiCostUsd?: number;
	    zaiInputTokens?: number;
	    zaiOutputTokens?: number;
	    zaiCacheHitTokens?: number;
	    zaiCacheMissTokens?: number;
	    openrouterCostUsd?: number;
	    openrouterInputTokens?: number;
	    openrouterOutputTokens?: number;
	    openrouterCacheHitTokens?: number;
	    openrouterCacheMissTokens?: number;
	    qwenCostUsd?: number;
	    qwenInputTokens?: number;
	    qwenOutputTokens?: number;
	    qwenCacheHitTokens?: number;
	    qwenCacheMissTokens?: number;
	    kimiCostUsd?: number;
	    kimiInputTokens?: number;
	    kimiOutputTokens?: number;
	    kimiCacheHitTokens?: number;
	    kimiCacheMissTokens?: number;
	    yandexCostUsd?: number;
	    yandexInputTokens?: number;
	    yandexOutputTokens?: number;
	    yandexCacheHitTokens?: number;
	    yandexCacheMissTokens?: number;
	    localCostUsd?: number;
	    localInputTokens?: number;
	    localOutputTokens?: number;
	    localCacheHitTokens?: number;
	    localCacheMissTokens?: number;
	
	    static createFrom(source: any = {}) {
	        return new Session(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.itemsJson = source["itemsJson"];
	        this.history = this.convertValues(source["history"], llm.Message);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	        this.model = source["model"];
	        this.providerId = source["providerId"];
	        this.costUsd = source["costUsd"];
	        this.inputTokens = source["inputTokens"];
	        this.outputTokens = source["outputTokens"];
	        this.deepseekCostUsd = source["deepseekCostUsd"];
	        this.deepseekInputTokens = source["deepseekInputTokens"];
	        this.deepseekOutputTokens = source["deepseekOutputTokens"];
	        this.deepseekCacheHitTokens = source["deepseekCacheHitTokens"];
	        this.deepseekCacheMissTokens = source["deepseekCacheMissTokens"];
	        this.zaiCostUsd = source["zaiCostUsd"];
	        this.zaiInputTokens = source["zaiInputTokens"];
	        this.zaiOutputTokens = source["zaiOutputTokens"];
	        this.zaiCacheHitTokens = source["zaiCacheHitTokens"];
	        this.zaiCacheMissTokens = source["zaiCacheMissTokens"];
	        this.openrouterCostUsd = source["openrouterCostUsd"];
	        this.openrouterInputTokens = source["openrouterInputTokens"];
	        this.openrouterOutputTokens = source["openrouterOutputTokens"];
	        this.openrouterCacheHitTokens = source["openrouterCacheHitTokens"];
	        this.openrouterCacheMissTokens = source["openrouterCacheMissTokens"];
	        this.qwenCostUsd = source["qwenCostUsd"];
	        this.qwenInputTokens = source["qwenInputTokens"];
	        this.qwenOutputTokens = source["qwenOutputTokens"];
	        this.qwenCacheHitTokens = source["qwenCacheHitTokens"];
	        this.qwenCacheMissTokens = source["qwenCacheMissTokens"];
	        this.kimiCostUsd = source["kimiCostUsd"];
	        this.kimiInputTokens = source["kimiInputTokens"];
	        this.kimiOutputTokens = source["kimiOutputTokens"];
	        this.kimiCacheHitTokens = source["kimiCacheHitTokens"];
	        this.kimiCacheMissTokens = source["kimiCacheMissTokens"];
	        this.yandexCostUsd = source["yandexCostUsd"];
	        this.yandexInputTokens = source["yandexInputTokens"];
	        this.yandexOutputTokens = source["yandexOutputTokens"];
	        this.yandexCacheHitTokens = source["yandexCacheHitTokens"];
	        this.yandexCacheMissTokens = source["yandexCacheMissTokens"];
	        this.localCostUsd = source["localCostUsd"];
	        this.localInputTokens = source["localInputTokens"];
	        this.localOutputTokens = source["localOutputTokens"];
	        this.localCacheHitTokens = source["localCacheHitTokens"];
	        this.localCacheMissTokens = source["localCacheMissTokens"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ProjectBundle {
	    project: string;
	    activeId: string;
	    sessions: Session[];
	
	    static createFrom(source: any = {}) {
	        return new ProjectBundle(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.project = source["project"];
	        this.activeId = source["activeId"];
	        this.sessions = this.convertValues(source["sessions"], Session);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace config {
	
	export class GitHost {
	    name: string;
	    kind: string;
	    baseUrl?: string;
	    sshBase?: string;
	    owner?: string;
	    pushToCreate?: boolean;
	    default?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new GitHost(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.kind = source["kind"];
	        this.baseUrl = source["baseUrl"];
	        this.sshBase = source["sshBase"];
	        this.owner = source["owner"];
	        this.pushToCreate = source["pushToCreate"];
	        this.default = source["default"];
	    }
	}
	export class MCPServerSettings {
	    id: string;
	    label?: string;
	    enabled: boolean;
	    transport?: string;
	    command?: string;
	    args?: string[];
	    env?: Record<string, string>;
	    cwd?: string;
	    url?: string;
	    headers?: Record<string, string>;
	    clientId?: string;
	    allowPrivate?: boolean;
	    timeoutSec?: number;
	    enabledTools?: string[];
	
	    static createFrom(source: any = {}) {
	        return new MCPServerSettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.enabled = source["enabled"];
	        this.transport = source["transport"];
	        this.command = source["command"];
	        this.args = source["args"];
	        this.env = source["env"];
	        this.cwd = source["cwd"];
	        this.url = source["url"];
	        this.headers = source["headers"];
	        this.clientId = source["clientId"];
	        this.allowPrivate = source["allowPrivate"];
	        this.timeoutSec = source["timeoutSec"];
	        this.enabledTools = source["enabledTools"];
	    }
	}

}

export namespace costing {
	
	export class ModelPrice {
	    provider: string;
	    model: string;
	    inputUsd: number;
	    outputUsd: number;
	    cacheHitUsd?: number;
	    inputOffUsd?: number;
	    outputOffUsd?: number;
	    cacheHitOffUsd?: number;
	    strength: number;
	    note?: string;
	    free?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ModelPrice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.provider = source["provider"];
	        this.model = source["model"];
	        this.inputUsd = source["inputUsd"];
	        this.outputUsd = source["outputUsd"];
	        this.cacheHitUsd = source["cacheHitUsd"];
	        this.inputOffUsd = source["inputOffUsd"];
	        this.outputOffUsd = source["outputOffUsd"];
	        this.cacheHitOffUsd = source["cacheHitOffUsd"];
	        this.strength = source["strength"];
	        this.note = source["note"];
	        this.free = source["free"];
	    }
	}
	export class PeakInfo {
	    peak: boolean;
	    tooltip: string;
	    windowsLocal: string;
	    windowsBeijing: string;
	
	    static createFrom(source: any = {}) {
	        return new PeakInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.peak = source["peak"];
	        this.tooltip = source["tooltip"];
	        this.windowsLocal = source["windowsLocal"];
	        this.windowsBeijing = source["windowsBeijing"];
	    }
	}

}

export namespace deepseek {
	
	export class CurrencyBalance {
	    currency: string;
	    available: number;
	    granted: number;
	    toppedUp: number;
	
	    static createFrom(source: any = {}) {
	        return new CurrencyBalance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currency = source["currency"];
	        this.available = source["available"];
	        this.granted = source["granted"];
	        this.toppedUp = source["toppedUp"];
	    }
	}
	export class AccountBalance {
	    ok: boolean;
	    availableUsd: number;
	    grantedUsd: number;
	    toppedUpUsd: number;
	    currency: string;
	    balances: CurrencyBalance[];
	    isAvailable: boolean;
	    source: string;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new AccountBalance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.availableUsd = source["availableUsd"];
	        this.grantedUsd = source["grantedUsd"];
	        this.toppedUpUsd = source["toppedUpUsd"];
	        this.currency = source["currency"];
	        this.balances = this.convertValues(source["balances"], CurrencyBalance);
	        this.isAvailable = source["isAvailable"];
	        this.source = source["source"];
	        this.detail = source["detail"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace kimi {
	
	export class AccountBalance {
	    ok: boolean;
	    availableUsd: number;
	    voucherUsd: number;
	    cashUsd: number;
	    currency: string;
	    source: string;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new AccountBalance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.availableUsd = source["availableUsd"];
	        this.voucherUsd = source["voucherUsd"];
	        this.cashUsd = source["cashUsd"];
	        this.currency = source["currency"];
	        this.source = source["source"];
	        this.detail = source["detail"];
	    }
	}

}

export namespace llm {
	
	export class VideoURL {
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new VideoURL(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	    }
	}
	export class ImageURL {
	    url: string;
	    detail?: string;
	
	    static createFrom(source: any = {}) {
	        return new ImageURL(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.url = source["url"];
	        this.detail = source["detail"];
	    }
	}
	export class ContentPart {
	    type: string;
	    text?: string;
	    image_url?: ImageURL;
	    video_url?: VideoURL;
	
	    static createFrom(source: any = {}) {
	        return new ContentPart(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.text = source["text"];
	        this.image_url = this.convertValues(source["image_url"], ImageURL);
	        this.video_url = this.convertValues(source["video_url"], VideoURL);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class FunctionCall {
	    name: string;
	    arguments: string;
	
	    static createFrom(source: any = {}) {
	        return new FunctionCall(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.arguments = source["arguments"];
	    }
	}
	
	export class ToolCall {
	    id: string;
	    type: string;
	    function: FunctionCall;
	
	    static createFrom(source: any = {}) {
	        return new ToolCall(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.type = source["type"];
	        this.function = this.convertValues(source["function"], FunctionCall);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Message {
	    role: string;
	    content?: string;
	    name?: string;
	    tool_call_id?: string;
	    tool_calls?: ToolCall[];
	    reasoning_content?: string;
	
	    static createFrom(source: any = {}) {
	        return new Message(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.role = source["role"];
	        this.content = source["content"];
	        this.name = source["name"];
	        this.tool_call_id = source["tool_call_id"];
	        this.tool_calls = this.convertValues(source["tool_calls"], ToolCall);
	        this.reasoning_content = source["reasoning_content"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ThinkingBlock {
	    thinking: string;
	    signature?: string;
	
	    static createFrom(source: any = {}) {
	        return new ThinkingBlock(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.thinking = source["thinking"];
	        this.signature = source["signature"];
	    }
	}
	

}

export namespace main {
	
	export class BalanceWallet {
	    currency: string;
	    available: number;
	    granted: number;
	    toppedUp: number;
	
	    static createFrom(source: any = {}) {
	        return new BalanceWallet(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currency = source["currency"];
	        this.available = source["available"];
	        this.granted = source["granted"];
	        this.toppedUp = source["toppedUp"];
	    }
	}
	export class ChatTranscript {
	    sessionId: string;
	    project: string;
	    itemsJson: string;
	    historyLen: number;
	
	    static createFrom(source: any = {}) {
	        return new ChatTranscript(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sessionId = source["sessionId"];
	        this.project = source["project"];
	        this.itemsJson = source["itemsJson"];
	        this.historyLen = source["historyLen"];
	    }
	}
	export class ModelGroup {
	    category: string;
	    label: string;
	    models: string[];
	
	    static createFrom(source: any = {}) {
	        return new ModelGroup(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.category = source["category"];
	        this.label = source["label"];
	        this.models = source["models"];
	    }
	}
	export class ModelLabel {
	    id: string;
	    label: string;
	    category?: string;
	    tools?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ModelLabel(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.category = source["category"];
	        this.tools = source["tools"];
	    }
	}
	export class ModelCatalog {
	    models: ModelLabel[];
	    groups?: ModelGroup[];
	    source: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new ModelCatalog(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.models = this.convertValues(source["models"], ModelLabel);
	        this.groups = this.convertValues(source["groups"], ModelGroup);
	        this.source = source["source"];
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class UsageStats {
	    provider: string;
	    costUsd: number;
	    inputTokens: number;
	    outputTokens: number;
	    cacheHitTokens: number;
	    cacheMissTokens: number;
	    chatCostUsd: number;
	    chatInputTokens: number;
	    chatOutputTokens: number;
	    chatCacheHitTokens: number;
	    chatCacheMissTokens: number;
	    balanceOk: boolean;
	    balanceUsd: number;
	    balanceDetail: string;
	    balanceToppedUp: number;
	    balanceGranted: number;
	    balances: BalanceWallet[];
	
	    static createFrom(source: any = {}) {
	        return new UsageStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.provider = source["provider"];
	        this.costUsd = source["costUsd"];
	        this.inputTokens = source["inputTokens"];
	        this.outputTokens = source["outputTokens"];
	        this.cacheHitTokens = source["cacheHitTokens"];
	        this.cacheMissTokens = source["cacheMissTokens"];
	        this.chatCostUsd = source["chatCostUsd"];
	        this.chatInputTokens = source["chatInputTokens"];
	        this.chatOutputTokens = source["chatOutputTokens"];
	        this.chatCacheHitTokens = source["chatCacheHitTokens"];
	        this.chatCacheMissTokens = source["chatCacheMissTokens"];
	        this.balanceOk = source["balanceOk"];
	        this.balanceUsd = source["balanceUsd"];
	        this.balanceDetail = source["balanceDetail"];
	        this.balanceToppedUp = source["balanceToppedUp"];
	        this.balanceGranted = source["balanceGranted"];
	        this.balances = this.convertValues(source["balances"], BalanceWallet);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class WelcomeInfo {
	    show: boolean;
	    name: string;
	    version: string;
	    eyebrow: string;
	    versionLabel: string;
	    whatsNew: string;
	    continueLabel: string;
	    highlights: string[];
	    locale: string;
	
	    static createFrom(source: any = {}) {
	        return new WelcomeInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.show = source["show"];
	        this.name = source["name"];
	        this.version = source["version"];
	        this.eyebrow = source["eyebrow"];
	        this.versionLabel = source["versionLabel"];
	        this.whatsNew = source["whatsNew"];
	        this.continueLabel = source["continueLabel"];
	        this.highlights = source["highlights"];
	        this.locale = source["locale"];
	    }
	}

}

export namespace mcp {
	
	export class InstallResult {
	    presetId: string;
	    ok: boolean;
	    message: string;
	    command?: string;
	    args?: string[];
	    already?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new InstallResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.presetId = source["presetId"];
	        this.ok = source["ok"];
	        this.message = source["message"];
	        this.command = source["command"];
	        this.args = source["args"];
	        this.already = source["already"];
	    }
	}
	export class InstallSpec {
	    kind: string;
	    package: string;
	    binary?: string;
	    serveArgs?: string[];
	
	    static createFrom(source: any = {}) {
	        return new InstallSpec(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.package = source["package"];
	        this.binary = source["binary"];
	        this.serveArgs = source["serveArgs"];
	    }
	}
	export class ServerConfig {
	    id: string;
	    label?: string;
	    enabled: boolean;
	    transport?: string;
	    command?: string;
	    args?: string[];
	    env?: Record<string, string>;
	    cwd?: string;
	    url?: string;
	    headers?: Record<string, string>;
	    clientId?: string;
	    allowPrivate?: boolean;
	    timeoutSec?: number;
	    enabledTools?: string[];
	
	    static createFrom(source: any = {}) {
	        return new ServerConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.enabled = source["enabled"];
	        this.transport = source["transport"];
	        this.command = source["command"];
	        this.args = source["args"];
	        this.env = source["env"];
	        this.cwd = source["cwd"];
	        this.url = source["url"];
	        this.headers = source["headers"];
	        this.clientId = source["clientId"];
	        this.allowPrivate = source["allowPrivate"];
	        this.timeoutSec = source["timeoutSec"];
	        this.enabledTools = source["enabledTools"];
	    }
	}
	export class Preset {
	    id: string;
	    label: string;
	    description: string;
	    server: ServerConfig;
	    suggestedTools?: string[];
	    install: InstallSpec;
	    usageHint?: string;
	
	    static createFrom(source: any = {}) {
	        return new Preset(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.description = source["description"];
	        this.server = this.convertValues(source["server"], ServerConfig);
	        this.suggestedTools = source["suggestedTools"];
	        this.install = this.convertValues(source["install"], InstallSpec);
	        this.usageHint = source["usageHint"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class Status {
	    id: string;
	    label: string;
	    enabled: boolean;
	    transport: string;
	    state: string;
	    error?: string;
	    toolCount: number;
	    enabledCount: number;
	    tools?: string[];
	    logs?: string[];
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.label = source["label"];
	        this.enabled = source["enabled"];
	        this.transport = source["transport"];
	        this.state = source["state"];
	        this.error = source["error"];
	        this.toolCount = source["toolCount"];
	        this.enabledCount = source["enabledCount"];
	        this.tools = source["tools"];
	        this.logs = source["logs"];
	    }
	}

}

export namespace openrouter {
	
	export class AccountBalance {
	    ok: boolean;
	    availableUsd: number;
	    usedUsd: number;
	    totalUsd: number;
	    source: string;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new AccountBalance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.availableUsd = source["availableUsd"];
	        this.usedUsd = source["usedUsd"];
	        this.totalUsd = source["totalUsd"];
	        this.source = source["source"];
	        this.detail = source["detail"];
	    }
	}

}

export namespace providernews {
	
	export class Item {
	    id: string;
	    provider: string;
	    title: string;
	    date?: string;
	    url: string;
	    analysis?: string;
	    new?: boolean;
	    seen?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Item(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.provider = source["provider"];
	        this.title = source["title"];
	        this.date = source["date"];
	        this.url = source["url"];
	        this.analysis = source["analysis"];
	        this.new = source["new"];
	        this.seen = source["seen"];
	    }
	}
	export class SourceError {
	    provider: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new SourceError(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.provider = source["provider"];
	        this.message = source["message"];
	    }
	}
	export class Payload {
	    items: Item[];
	    updatedAt?: string;
	    newCount: number;
	    stale: boolean;
	    errors?: SourceError[];
	    analysisNotice?: string;
	
	    static createFrom(source: any = {}) {
	        return new Payload(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], Item);
	        this.updatedAt = source["updatedAt"];
	        this.newCount = source["newCount"];
	        this.stale = source["stale"];
	        this.errors = this.convertValues(source["errors"], SourceError);
	        this.analysisNotice = source["analysisNotice"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace rules {
	
	export class Rule {
	    source: string;
	    path: string;
	    name: string;
	    description: string;
	    alwaysApply: boolean;
	    globs: string;
	    content: string;
	
	    static createFrom(source: any = {}) {
	        return new Rule(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	        this.path = source["path"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.alwaysApply = source["alwaysApply"];
	        this.globs = source["globs"];
	        this.content = source["content"];
	    }
	}
	export class Bundle {
	    globalDir: string;
	    projectDir: string;
	    global: Rule[];
	    project: Rule[];
	
	    static createFrom(source: any = {}) {
	        return new Bundle(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.globalDir = source["globalDir"];
	        this.projectDir = source["projectDir"];
	        this.global = this.convertValues(source["global"], Rule);
	        this.project = this.convertValues(source["project"], Rule);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class Status {
	    name: string;
	    source: string;
	    path: string;
	    description: string;
	    globs: string;
	    alwaysApply: boolean;
	    state: string;
	    reason: string;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.source = source["source"];
	        this.path = source["path"];
	        this.description = source["description"];
	        this.globs = source["globs"];
	        this.alwaysApply = source["alwaysApply"];
	        this.state = source["state"];
	        this.reason = source["reason"];
	    }
	}

}

export namespace spec {
	
	export class Intent {
	    id?: string;
	    kind: string;
	    x?: number;
	    y?: number;
	    x2?: number;
	    y2?: number;
	    dx?: number;
	    dy?: number;
	    button?: string;
	    key?: string;
	    keys?: string[];
	    text?: string;
	    holdMs?: number;
	    wheel?: number;
	    confirmKind?: string;
	    message?: string;
	    windowId?: string;
	    monitorId?: string;
	    title?: string;
	    exe?: string;
	    surface?: string;
	
	    static createFrom(source: any = {}) {
	        return new Intent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.kind = source["kind"];
	        this.x = source["x"];
	        this.y = source["y"];
	        this.x2 = source["x2"];
	        this.y2 = source["y2"];
	        this.dx = source["dx"];
	        this.dy = source["dy"];
	        this.button = source["button"];
	        this.key = source["key"];
	        this.keys = source["keys"];
	        this.text = source["text"];
	        this.holdMs = source["holdMs"];
	        this.wheel = source["wheel"];
	        this.confirmKind = source["confirmKind"];
	        this.message = source["message"];
	        this.windowId = source["windowId"];
	        this.monitorId = source["monitorId"];
	        this.title = source["title"];
	        this.exe = source["exe"];
	        this.surface = source["surface"];
	    }
	}
	export class Decision {
	    intent: string;
	    actions: Intent[];
	    done: boolean;
	    stepDone?: boolean;
	    replan?: boolean;
	    askUser?: string;
	    confidence?: number;
	
	    static createFrom(source: any = {}) {
	        return new Decision(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.intent = source["intent"];
	        this.actions = this.convertValues(source["actions"], Intent);
	        this.done = source["done"];
	        this.stepDone = source["stepDone"];
	        this.replan = source["replan"];
	        this.askUser = source["askUser"];
	        this.confidence = source["confidence"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class FrameMeta {
	    seq: number;
	    nativeW: number;
	    nativeH: number;
	    modelW: number;
	    modelH: number;
	    dpi: number;
	    black: boolean;
	    capturedAtUnixMs: number;
	
	    static createFrom(source: any = {}) {
	        return new FrameMeta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.seq = source["seq"];
	        this.nativeW = source["nativeW"];
	        this.nativeH = source["nativeH"];
	        this.modelW = source["modelW"];
	        this.modelH = source["modelH"];
	        this.dpi = source["dpi"];
	        this.black = source["black"];
	        this.capturedAtUnixMs = source["capturedAtUnixMs"];
	    }
	}
	
	export class Rect {
	    x: number;
	    y: number;
	    w: number;
	    h: number;
	
	    static createFrom(source: any = {}) {
	        return new Rect(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.x = source["x"];
	        this.y = source["y"];
	        this.w = source["w"];
	        this.h = source["h"];
	    }
	}
	export class MonitorInfo {
	    id: string;
	    rect: Rect;
	    dpi: number;
	    primary: boolean;
	
	    static createFrom(source: any = {}) {
	        return new MonitorInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.rect = this.convertValues(source["rect"], Rect);
	        this.dpi = source["dpi"];
	        this.primary = source["primary"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Permissions {
	    captureOk: boolean;
	    inputOk: boolean;
	    detail?: string;
	
	    static createFrom(source: any = {}) {
	        return new Permissions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.captureOk = source["captureOk"];
	        this.inputOk = source["inputOk"];
	        this.detail = source["detail"];
	    }
	}
	
	export class Target {
	    kind: string;
	    windowId?: string;
	    monitorId?: string;
	    title?: string;
	    pid?: number;
	    exe?: string;
	
	    static createFrom(source: any = {}) {
	        return new Target(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.windowId = source["windowId"];
	        this.monitorId = source["monitorId"];
	        this.title = source["title"];
	        this.pid = source["pid"];
	        this.exe = source["exe"];
	    }
	}
	export class StartRequest {
	    mode: string;
	    goal: string;
	    target: Target;
	    policy?: string;
	    chatSessionId?: string;
	
	    static createFrom(source: any = {}) {
	        return new StartRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.goal = source["goal"];
	        this.target = this.convertValues(source["target"], Target);
	        this.policy = source["policy"];
	        this.chatSessionId = source["chatSessionId"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Status {
	    state: string;
	    sessionId?: string;
	    mode?: string;
	    goal?: string;
	    target?: Target;
	    pauseReason?: string;
	    intent?: string;
	    heldKeys?: string[];
	    frame?: FrameMeta;
	    policy?: string;
	    lastError?: string;
	    step: number;
	    planStep?: number;
	    planTotal?: number;
	    planText?: string;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.sessionId = source["sessionId"];
	        this.mode = source["mode"];
	        this.goal = source["goal"];
	        this.target = this.convertValues(source["target"], Target);
	        this.pauseReason = source["pauseReason"];
	        this.intent = source["intent"];
	        this.heldKeys = source["heldKeys"];
	        this.frame = this.convertValues(source["frame"], FrameMeta);
	        this.policy = source["policy"];
	        this.lastError = source["lastError"];
	        this.step = source["step"];
	        this.planStep = source["planStep"];
	        this.planTotal = source["planTotal"];
	        this.planText = source["planText"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class WindowInfo {
	    kind: string;
	    windowId?: string;
	    monitorId?: string;
	    title?: string;
	    pid?: number;
	    exe?: string;
	    rect: Rect;
	    minimized: boolean;
	    foreground: boolean;
	
	    static createFrom(source: any = {}) {
	        return new WindowInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.windowId = source["windowId"];
	        this.monitorId = source["monitorId"];
	        this.title = source["title"];
	        this.pid = source["pid"];
	        this.exe = source["exe"];
	        this.rect = this.convertValues(source["rect"], Rect);
	        this.minimized = source["minimized"];
	        this.foreground = source["foreground"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace update {
	
	export class Info {
	    available: boolean;
	    current: string;
	    latest?: string;
	    notes?: string;
	    url?: string;
	    assetName?: string;
	    assetUrl?: string;
	    assetSize?: number;
	    assetFound: boolean;
	    sameVersion?: boolean;
	    buildDiffers?: boolean;
	    buildHash?: string;
	    localHash?: string;
	    source?: string;
	    mirrorError?: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new Info(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.current = source["current"];
	        this.latest = source["latest"];
	        this.notes = source["notes"];
	        this.url = source["url"];
	        this.assetName = source["assetName"];
	        this.assetUrl = source["assetUrl"];
	        this.assetSize = source["assetSize"];
	        this.assetFound = source["assetFound"];
	        this.sameVersion = source["sameVersion"];
	        this.buildDiffers = source["buildDiffers"];
	        this.buildHash = source["buildHash"];
	        this.localHash = source["localHash"];
	        this.source = source["source"];
	        this.mirrorError = source["mirrorError"];
	        this.error = source["error"];
	    }
	}

}

export namespace workspace {
	
	export class Entry {
	    name: string;
	    path: string;
	    isDir: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Entry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.isDir = source["isDir"];
	    }
	}
	export class Project {
	    name: string;
	    path: string;
	    roots?: string[];
	    opened: string;
	    iconUrl?: string;
	    locked?: boolean;
	    workspace?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Project(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.roots = source["roots"];
	        this.opened = source["opened"];
	        this.iconUrl = source["iconUrl"];
	        this.locked = source["locked"];
	        this.workspace = source["workspace"];
	    }
	}

}

export namespace zai {
	
	export class AccountBalance {
	    ok: boolean;
	    availableUsd: number;
	    usedUsd: number;
	    source: string;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new AccountBalance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.availableUsd = source["availableUsd"];
	        this.usedUsd = source["usedUsd"];
	        this.source = source["source"];
	        this.detail = source["detail"];
	    }
	}

}

