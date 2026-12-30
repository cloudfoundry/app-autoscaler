package main

import (
	"fmt"
	"os"
	"time"

	"code.cloudfoundry.org/app-autoscaler/src/autoscaler/api/brokerserver"
	"code.cloudfoundry.org/app-autoscaler/src/autoscaler/api/config"
	"code.cloudfoundry.org/app-autoscaler/src/autoscaler/api/publicapiserver"
	"code.cloudfoundry.org/app-autoscaler/src/autoscaler/cred_helper"
	"code.cloudfoundry.org/app-autoscaler/src/autoscaler/db"
	"code.cloudfoundry.org/app-autoscaler/src/autoscaler/db/sqldb"
	"code.cloudfoundry.org/app-autoscaler/src/autoscaler/healthendpoint"
	"code.cloudfoundry.org/app-autoscaler/src/autoscaler/ratelimiter"
	"code.cloudfoundry.org/app-autoscaler/src/autoscaler/startup"

	"code.cloudfoundry.org/lager/v3"
	"github.com/cloudfoundry-community/go-cfenv"
)

func main() {
	path := startup.ParseFlags()

	vcapConfiguration, _ := startup.LoadVCAPConfiguration()

	conf, err := config.LoadConfig(path, vcapConfiguration)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stdout, "failed to read/validate config file '%s' : %s\n", path, err.Error())
		os.Exit(1)
	}

	startup.SetupEnvironment(conf.FipsMode)

	logger := startup.InitLogger(&conf.Logging, "api")

	policyDb := sqldb.CreatePolicyDb(conf.Db[db.PolicyDb], logger)
	defer func() { _ = policyDb.Close() }()
	logger.Debug("Connected to PolicyDB")

	var credentialProvider cred_helper.Credentials
	if conf.CustomMetricsAuthConfig != nil {
		credentialProvider = cred_helper.CredentialsProvider(
			conf.CustomMetricsAuthConfig.BasicAuthHandlingImplConfig,
			conf.Db, 10*time.Second, 10*time.Minute, logger, policyDb)
	}
	defer func() {
		if credentialProvider != nil {
			_ = credentialProvider.Close()
		}
	}()

	httpStatusCollector := healthendpoint.NewHTTPStatusCollector("autoscaler", "golangapiserver")

	cfClient := startup.CreateAndLoginCFClient(&conf.CF, logger)
	logger.Debug("Successfully logged into CF", lager.Data{"API": conf.CF.API})

	bindingDb, err := sqldb.NewBindingSQLDB(conf.Db[db.BindingDb], logger.Session("bindingdb-db"))
	startup.ExitOnError(err, logger, "failed to connect bindingdb database")
	defer func() { _ = bindingDb.Close() }()
	checkBindingFunc := func(appId string) bool {
		return bindingDb.CheckServiceBinding(appId)
	}
	brokerServer := brokerserver.NewBrokerServer(logger.Session("broker_http_server"), conf,
		bindingDb, policyDb, httpStatusCollector, cfClient, credentialProvider)

	rateLimiter := ratelimiter.DefaultRateLimiter(conf.RateLimit.MaxAmount, conf.RateLimit.ValidDuration, logger.Session("api-ratelimiter"))

	publicApiServer := publicapiserver.NewPublicApiServer(
		logger.Session("public_api_http_server"), conf, policyDb, bindingDb,
		credentialProvider, checkBindingFunc, cfClient, httpStatusCollector,
		rateLimiter, brokerServer)

	applicationServer := startup.ApplicationServer(
		startup.Server("public_api_http_server", publicApiServer.CreateMtlsServer),
		startup.Server("unified_server", publicApiServer.CreateCFServer),
	)
	servers := []startup.ServerBuilder{applicationServer}
	if !cfenv.IsRunningOnCF() {
		// On CF, the broker routes are served by the unified application listener.
		servers = append(servers, startup.Server("broker", brokerServer.CreateServer))
	}
	servers = append(servers, startup.Server("health_server", publicApiServer.CreateHealthServer))
	startup.StartService(logger, servers...)
}
