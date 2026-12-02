package org.cloudfoundry.autoscaler.scheduler.health;

import static org.assertj.core.api.Assertions.assertThat;

import io.prometheus.client.exporter.HTTPServer;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.resttestclient.autoconfigure.AutoConfigureRestTestClient;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.test.context.SpringBootTest.WebEnvironment;
import org.springframework.test.annotation.DirtiesContext;
import org.springframework.test.annotation.DirtiesContext.ClassMode;
import org.springframework.test.web.servlet.client.ExchangeResult;
import org.springframework.test.web.servlet.client.RestTestClient;

@AutoConfigureRestTestClient
@SpringBootTest(webEnvironment = WebEnvironment.RANDOM_PORT)
@DirtiesContext(classMode = ClassMode.BEFORE_CLASS)
public class SchedulerHealthDefaultEndpointTest {

  @Autowired private RestTestClient restTestClient;

  @Autowired private HTTPServer metricsServer;

  @Test
  public void metricsShouldBeAvailable() {
    ExchangeResult response = this.restTestClient.get().uri(metricsUrl()).exchange().returnResult();
    assertThat(response.getStatus().value())
        .describedAs("Http status code should be OK")
        .isEqualTo(200);
  }

  private String metricsUrl() {
    return "http://localhost:" + metricsServer.getPort() + "/metrics";
  }
}
