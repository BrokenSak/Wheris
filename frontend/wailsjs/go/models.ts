export namespace main {
	
	export class Bookmark {
	    name: string;
	    host: string;
	    folder: string;
	
	    static createFrom(source: any = {}) {
	        return new Bookmark(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.host = source["host"];
	        this.folder = source["folder"];
	    }
	}
	export class EasyLogin {
	    user: string;
	    mods: number;
	    vk: number;
	    keys: string;
	    mode: string;
	    enter: boolean;
	
	    static createFrom(source: any = {}) {
	        return new EasyLogin(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.user = source["user"];
	        this.mods = source["mods"];
	        this.vk = source["vk"];
	        this.keys = source["keys"];
	        this.mode = source["mode"];
	        this.enter = source["enter"];
	    }
	}
	export class Config {
	    users_vcenters: Record<string, Array<string>>;
	    users_prisms: Record<string, Array<string>>;
	    easy_logins: EasyLogin[];
	    disable_update_check: boolean;
	    language: string;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.users_vcenters = source["users_vcenters"];
	        this.users_prisms = source["users_prisms"];
	        this.easy_logins = this.convertValues(source["easy_logins"], EasyLogin);
	        this.disable_update_check = source["disable_update_check"];
	        this.language = source["language"];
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
	
	export class PasswordProblem {
	    user: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new PasswordProblem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.user = source["user"];
	        this.error = source["error"];
	    }
	}
	export class VMInfo {
	    name: string;
	    ip: string;
	    vcenter: string;
	    cluster: string;
	    host: string;
	    state: string;
	    type: string;
	    cpu: string;
	    ram: string;
	    allocated_space: string;
	    datastore: string;
	    is_error: boolean;
	    ui_url: string;
	
	    static createFrom(source: any = {}) {
	        return new VMInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.ip = source["ip"];
	        this.vcenter = source["vcenter"];
	        this.cluster = source["cluster"];
	        this.host = source["host"];
	        this.state = source["state"];
	        this.type = source["type"];
	        this.cpu = source["cpu"];
	        this.ram = source["ram"];
	        this.allocated_space = source["allocated_space"];
	        this.datastore = source["datastore"];
	        this.is_error = source["is_error"];
	        this.ui_url = source["ui_url"];
	    }
	}
	export class SearchResult {
	    rows: VMInfo[];
	    updatedAt: number;
	    refreshing: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rows = this.convertValues(source["rows"], VMInfo);
	        this.updatedAt = source["updatedAt"];
	        this.refreshing = source["refreshing"];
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
	export class UpdateInfo {
	    available: boolean;
	    current: string;
	    latest: string;
	    pageUrl: string;
	    downloadUrl: string;
	    digest: string;
	    size: number;
	
	    static createFrom(source: any = {}) {
	        return new UpdateInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.current = source["current"];
	        this.latest = source["latest"];
	        this.pageUrl = source["pageUrl"];
	        this.downloadUrl = source["downloadUrl"];
	        this.digest = source["digest"];
	        this.size = source["size"];
	    }
	}

}

