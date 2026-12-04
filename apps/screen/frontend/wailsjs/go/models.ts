export namespace config {
	
	export class Public {
	    source: string;
	    apiBase: string;
	    eventSlug: string;
	    netFilePath: string;
	    netFileBackup: string;
	    netFileEvent: string;
	    intervalSec: number;
	    idleReturnSec: number;
	    rotationSec: number;
	    arrivalSec: number;
	    mockStepSec: number;
	    kiosk: boolean;
	    backgroundMode: string;
	    backgroundVersion: string;
	    runnerColumns: string[];
	
	    static createFrom(source: any = {}) {
	        return new Public(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	        this.apiBase = source["apiBase"];
	        this.eventSlug = source["eventSlug"];
	        this.netFilePath = source["netFilePath"];
	        this.netFileBackup = source["netFileBackup"];
	        this.netFileEvent = source["netFileEvent"];
	        this.intervalSec = source["intervalSec"];
	        this.idleReturnSec = source["idleReturnSec"];
	        this.rotationSec = source["rotationSec"];
	        this.arrivalSec = source["arrivalSec"];
	        this.mockStepSec = source["mockStepSec"];
	        this.kiosk = source["kiosk"];
	        this.backgroundMode = source["backgroundMode"];
	        this.backgroundVersion = source["backgroundVersion"];
	        this.runnerColumns = source["runnerColumns"];
	    }
	}

}

export namespace model {
	
	export class EventInfo {
	    name: string;
	    slug: string;
	    date: string;
	    imageUrl: string;
	    imageVersion: string;
	
	    static createFrom(source: any = {}) {
	        return new EventInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.slug = source["slug"];
	        this.date = source["date"];
	        this.imageUrl = source["imageUrl"];
	        this.imageVersion = source["imageVersion"];
	    }
	}
	export class EventSummary {
	    name: string;
	    slug: string;
	    date: string;
	    imageUrl: string;
	    recordsCount: number;
	
	    static createFrom(source: any = {}) {
	        return new EventSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.slug = source["slug"];
	        this.date = source["date"];
	        this.imageUrl = source["imageUrl"];
	        this.recordsCount = source["recordsCount"];
	    }
	}
	export class Runner {
	    id: string;
	    bib: number;
	    name: string;
	    modality: string;
	    modalityShort: string;
	    category: string;
	    categoryLabel: string;
	    sex: string;
	    position: number;
	    categoryPosition: number;
	    timeMs: number;
	    time: string;
	    pace: string;
	    tie: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Runner(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.bib = source["bib"];
	        this.name = source["name"];
	        this.modality = source["modality"];
	        this.modalityShort = source["modalityShort"];
	        this.category = source["category"];
	        this.categoryLabel = source["categoryLabel"];
	        this.sex = source["sex"];
	        this.position = source["position"];
	        this.categoryPosition = source["categoryPosition"];
	        this.timeMs = source["timeMs"];
	        this.time = source["time"];
	        this.pace = source["pace"];
	        this.tie = source["tie"];
	    }
	}
	export class LookupResult {
	    found: boolean;
	    runner: Runner;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new LookupResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.found = source["found"];
	        this.runner = this.convertValues(source["runner"], Runner);
	        this.message = source["message"];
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
	export class ModalityBoard {
	    name: string;
	    short: string;
	    total: number;
	    top: Runner[];
	
	    static createFrom(source: any = {}) {
	        return new ModalityBoard(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.short = source["short"];
	        this.total = source["total"];
	        this.top = this.convertValues(source["top"], Runner);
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
	    online: boolean;
	    loaded: boolean;
	    waiting: boolean;
	    lastUpdate: string;
	    error: string;
	    source: string;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.online = source["online"];
	        this.loaded = source["loaded"];
	        this.waiting = source["waiting"];
	        this.lastUpdate = source["lastUpdate"];
	        this.error = source["error"];
	        this.source = source["source"];
	    }
	}
	export class State {
	    event: EventInfo;
	    modalities: ModalityBoard[];
	    recent: Runner[];
	    status: Status;
	    version: number;
	
	    static createFrom(source: any = {}) {
	        return new State(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.event = this.convertValues(source["event"], EventInfo);
	        this.modalities = this.convertValues(source["modalities"], ModalityBoard);
	        this.recent = this.convertValues(source["recent"], Runner);
	        this.status = this.convertValues(source["status"], Status);
	        this.version = source["version"];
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

export namespace service {
	
	export class TestResult {
	    ok: boolean;
	    message: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new TestResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.message = source["message"];
	        this.count = source["count"];
	    }
	}

}

