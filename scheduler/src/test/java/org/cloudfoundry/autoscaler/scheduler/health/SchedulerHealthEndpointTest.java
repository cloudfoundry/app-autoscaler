package org.cloudfoundry.autoscaler.scheduler.health;

import static org.assertj.core.api.Assertions.assertThat;

import io.prometheus.client.exporter.HTTPServer;
import org.cloudfoundry.autoscaler.scheduler.conf.CfHttpConfiguration;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.resttestclient.autoconfigure.AutoConfigureRestTestClient;
import org.springframework.boot.test.context.SpringBootTest;
import org.springframework.boot.test.context.SpringBootTest.WebEnvironment;
import org.springframework.test.annotation.DirtiesContext;
import org.springframework.test.annotation.DirtiesContext.ClassMode;
import org.springframework.test.context.ActiveProfiles;
import org.springframework.test.web.servlet.client.EntityExchangeResult;
import org.springframework.test.web.servlet.client.ExchangeResult;
import org.springframework.test.web.servlet.client.RestTestClient;

@AutoConfigureRestTestClient
@SpringBootTest(webEnvironment = WebEnvironment.RANDOM_PORT)
@DirtiesContext(classMode = ClassMode.BEFORE_CLASS)
@ActiveProfiles("HealthAuth")
public class SchedulerHealthEndpointTest {

  @Autowired private RestTestClient restTestClient;

  @Autowired private HTTPServer metricsServer;

  @Autowired private CfHttpConfiguration cfHttpConfiguration;

  @Test
  public void givenCorrectCredentialsStandardMetricsShouldBeAvailable() {

    EntityExchangeResult<String> response =
        this.restTestClient
            .get()
            .uri(metricsUrl())
            .headers(headers -> headers.setBasicAuth("prometheus", "someHash"))
            .exchange()
            .expectBody(String.class)
            .returnResult();
    assertThat(response.getStatus().value())
        .describedAs("Http status code should be OK")
        .isEqualTo(200);
    String result = response.getResponseBody();
    assertThat(result)
        .contains("jvm_info")
        .contains("jvm_buffer_pool_used_bytes")
        .contains("jvm_buffer_pool_capacity_bytes")
        .contains("jvm_buffer_pool_used_buffers")
        .contains("jvm_gc_collection_seconds_count")
        .contains("jvm_gc_collection_seconds_sum")
        .contains("jvm_classes_loaded")
        .contains("jvm_classes_loaded_total")
        .contains("jvm_classes_unloaded_total")
        .contains("jvm_threads")
        .contains("jvm_memory_bytes")
        .contains("jvm_memory_pool_bytes")
        .contains("autoscaler_scheduler_data_source")
        .contains("autoscaler_scheduler_policy_db_data_source");
  }

  @Test
  public void givenIncorrectCredentials401ResultShouldBeGiven() {
    ExchangeResult response =
        this.restTestClient
            .get()
            .uri(metricsUrl())
            .headers(headers -> headers.setBasicAuth("bad", "auth"))
            .exchange()
            .returnResult();
    assertThat(response.getStatus().value()).isEqualTo(401);
  }

  private String metricsUrl() {
    return "http://localhost:" + metricsServer.getPort() + "/metrics";
  }

  @Test
  public void givenNoCredentials401ResultShouldBeGiven() {
    ExchangeResult response = this.restTestClient.get().uri(metricsUrl()).exchange().returnResult();
    assertThat(response.getStatus().value()).isEqualTo(401);
  }

  @Test
  public void givenCorrectPasswordAndWrongUsernameFailsWith401() {
    ExchangeResult response =
        this.restTestClient
            .get()
            .uri(metricsUrl())
            .headers(headers -> headers.setBasicAuth("bad", "someHash"))
            .exchange()
            .returnResult();
    assertThat(response.getStatus().value()).isEqualTo(401);
  }

  /**
   * /Health API Tests
   */
  @Test
  public void testHealthEndpointWithValidBasicAuthReturns200() {
    EntityExchangeResult<String> response =
        restTestClient
            .get()
            .uri(getHealthUrl())
            .headers(headers -> headers.setBasicAuth("health-username", "health-password"))
            .exchange()
            .expectBody(String.class)
            .returnResult();

    assertThat(response.getStatus().value()).isEqualTo(200);
    assertThat(response.getResponseBody()).contains("\"status\":\"UP\"");
  }

  @Test
  public void testHealthEndpointWithInvalidValidBasicAuthReturns401() {
    ExchangeResult response =
        restTestClient
            .get()
            .uri(getHealthUrl())
            .headers(headers -> headers.setBasicAuth("wrong-user", "wrong-password"))
            .exchange()
            .returnResult();

    assertThat(response.getStatus().value()).isEqualTo(401);
  }

  @Test
  public void testHealthEndpointWithoutBasicAuthReturns401() {
    ExchangeResult response = restTestClient.get().uri(getHealthUrl()).exchange().returnResult();
    assertThat(response.getStatus().value()).isEqualTo(401);
  }

  private String getHealthUrl() {
    return "http://localhost:" + cfHttpConfiguration.getPort() + "/health";
  }
}
