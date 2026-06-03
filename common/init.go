package common

import "flag"

var (
	Port   = flag.Int("port", 3000, "监听端口")
	LogDir = flag.String("log-dir", "./logs", "指定日志目录")
)

// func printHelp() {
// 	fmt.Println("ahut" + Version + " - 安工大聚合方案")
// }

// func InitEnv() {
// 	flag.Parse()

// 	envVersion := os.Getenv("VERSION")
// 	if envVersion != "" {
// 		Version = envVersion
// 	}

// 	if *PrintVersion {
// 		fmt.Println(Version)
// 		os.Exit(0)
// 	}

// 	if *PrintHelp {
// 		printHelp()
// 		os.Exit(0)
// 	}

// 	if os.Getenv("SESSION_SECRET") != "" {
// 		ss := os.Getenv("SESSION_SECRET")
// 		if ss == "random_string" {
// 			log.Println("WARNING: SESSION_SECRET is set to the default value 'random_string', please change it to a random string.")
// 			log.Println("警告：SESSION_SECRET被设置为默认值'random_string'，请修改为随机字符串。")
// 			log.Fatal("Please set SESSION_SECRET to a random string.")
// 		} else {
// 			SessionSecret = ss
// 		}
// 	}
// 	if os.Getenv("CRYPTO_SECRET") != "" {
// 		CryptoSecret = os.Getenv("CRYPTO_SECRET")
// 	} else {
// 		CryptoSecret = SessionSecret
// 	}
// 	if os.Getenv("SQLITE_PATH") != "" {
// 		SQLitePath = os.Getenv("SQLITE_PATH")
// 	}
// 	if *LogDir != "" {
// 		var err error
// 		*LogDir, err = filepath.Abs(*LogDir)
// 		if err != nil {
// 			log.Fatal(err)
// 		}
// 		if _, err := os.Stat(*LogDir); os.IsNotExist(err) {
// 			err = os.Mkdir(*LogDir, 0777)
// 			if err != nil {
// 				log.Fatal(err)
// 			}
// 		}
// 	}

// 	// 从 constants.go 初始化以前使用环境变量的变量
// 	DebugEnabled = os.Getenv("DEBUG") == "true"
// 	MemoryCacheEnabled = os.Getenv("MEMORY_CACHE_ENABLED") == "true"
// 	IsMasterNode = os.Getenv("NODE_TYPE") != "slave"
// 	NodeName = os.Getenv("NODE_NAME")
// 	TLSInsecureSkipVerify = GetEnvOrDefaultBool("TLS_INSECURE_SKIP_VERIFY", false)
// 	if TLSInsecureSkipVerify {
// 		if tr, ok := http.DefaultTransport.(*http.Transport); ok && tr != nil {
// 			if tr.TLSClientConfig != nil {
// 				tr.TLSClientConfig.InsecureSkipVerify = true
// 			} else {
// 				tr.TLSClientConfig = InsecureTLSConfig
// 			}
// 		}
// 	}

// 	// 解析 requestInterval 并设置 RequestInterval
// 	requestInterval, _ = strconv.Atoi(os.Getenv("POLLING_INTERVAL"))
// 	RequestInterval = time.Duration(requestInterval) * time.Second

// 	// 使用 GetEnvOrDefault 初始化变量
// 	SyncFrequency = GetEnvOrDefault("SYNC_FREQUENCY", 60)
// 	BatchUpdateInterval = GetEnvOrDefault("BATCH_UPDATE_INTERVAL", 5)
// 	RelayTimeout = GetEnvOrDefault("RELAY_TIMEOUT", 0)
// 	RelayMaxIdleConns = GetEnvOrDefault("RELAY_MAX_IDLE_CONNS", 500)
// 	RelayMaxIdleConnsPerHost = GetEnvOrDefault("RELAY_MAX_IDLE_CONNS_PER_HOST", 100)

// 	// 使用 GetEnvOrDefaultString 初始化字符串变量
// 	GeminiSafetySetting = GetEnvOrDefaultString("GEMINI_SAFETY_SETTING", "BLOCK_NONE")
// 	CohereSafetySetting = GetEnvOrDefaultString("COHERE_SAFETY_SETTING", "NONE")

// 	initConstantEnv()
// }
