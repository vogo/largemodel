/*
 * Licensed to the Apache Software Foundation (ASF) under one or more
 * contributor license agreements.  See the NOTICE file distributed with
 * this work for additional information regarding copyright ownership.
 * The ASF licenses this file to You under the Apache License, Version 2.0
 * the License.  You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package largemodel_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/vogo/largemodel/anthropic"
	largemodel "github.com/vogo/largemodel/model"
	"github.com/vogo/largemodel/model/middleware"
	"github.com/vogo/largemodel/openai"
	"github.com/vogo/largemodel/schema"
)

// ExampleNewCaller builds a caller over a single OpenAI endpoint. The type of
// the argument picks the protocol, and an unnamed lone endpoint is aliased
// "default". Passing an empty base URL uses OpenAI's own endpoint; any
// OpenAI-compatible endpoint works by passing its URL instead.
func ExampleNewCaller() {
	caller, err := largemodel.NewCaller(largemodel.OpenAIEndpoint{
		APIKey: "sk-your-key", BaseURL: "https://api.openai.com/v1",
	})
	if err != nil {
		log.Fatal(err)
	}

	// Wrap the caller in the governance middlewares. Ordering is meaningful:
	// the first listed is outermost. Retries are not among them — they happen
	// inside the caller's router pool.
	model := largemodel.New(
		caller,
		largemodel.WithMiddleware(
			middleware.NewTimeoutMiddleware(30*time.Second),
		),
	)

	fmt.Println(model.Protocol())
	// Output: openai-chat
}

// ExampleNewCaller_anthropic builds a model endpoint on Anthropic's Messages
// API. Only the endpoint type differs from the OpenAI example — that type is
// what selects the wire protocol, at compile time.
func ExampleNewCaller_anthropic() {
	// An empty base URL uses https://api.anthropic.com. Vendor headers are
	// set through the provider's own client options, and the pool's retry and
	// recovery behaviour through largemodel routing options.
	caller, err := largemodel.NewCaller(
		largemodel.AnthropicEndpoint{
			APIKey:  "sk-ant-your-key",
			BaseURL: "",
		},
		largemodel.WithAnthropicClientOptions(anthropic.WithBeta("context-1m-2025-08-07")),
		largemodel.WithRetryPolicy(time.Second, 2),
	)
	if err != nil {
		log.Fatal(err)
	}

	model := largemodel.New(
		caller,
		largemodel.WithMiddleware(
			middleware.NewLogMiddleware(),
		),
	)

	fmt.Println(model.Protocol())
	// Output: anthropic-messages
}

// ExampleBuildCaller_endpointStats shows per-endpoint health.
func ExampleBuildCaller_endpointStats() {
	caller, err := largemodel.BuildCaller(largemodel.OpenAIConfig{
		Endpoints: []largemodel.OpenAIEndpoint{
			{Alias: "only", APIKey: "sk-test", BaseURL: "https://api.openai.com/v1"},
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	stats := caller.EndpointStats()
	if len(stats) == 1 {
		fmt.Println(stats[0].Alias, stats[0].Status)
	}
	// Output: only available
}

// ExampleWrapCaller wraps a client the caller built itself. Nothing is routed,
// retried or health-tracked around it, so the result is a plain Caller with no
// endpoint health to report. The protocol follows from which backend methods
// the client implements.
func ExampleWrapCaller() {
	caller, err := largemodel.WrapCaller(openai.NewClient("sk-your-key"))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(caller.Protocol())
	// Output: openai-chat
}

// ExampleCaller_protocolMismatch shows that messages must match the caller's
// protocol.
func ExampleCaller_protocolMismatch() {
	caller, err := largemodel.BuildCaller(largemodel.OpenAIConfig{
		Endpoints: []largemodel.OpenAIEndpoint{{Alias: "default", APIKey: "sk-test"}},
	})
	if err != nil {
		log.Fatal(err)
	}

	model := largemodel.New(caller)
	foreign := schema.NewUserMessage(schema.ProtocolAnthropicMessages, "hi")
	_, err = model.Call(context.Background(), &largemodel.Request{
		Messages: []schema.Message{
			foreign,
		},
	})
	fmt.Println(err != nil)
	// Output: true
}

// ExampleRequireNativeCapabilities fails closed when structured output is
// requested from a caller that never declared the capability. The fake
// backend is not invoked.
func ExampleRequireNativeCapabilities() {
	fake := &largemodel.FakeCaller{
		Responses: []*largemodel.Response{
			largemodel.FakeStopResponse(schema.ProtocolOpenAIChat, `{"ok":true}`, schema.Usage{}),
		},
	}
	caller := largemodel.RequireNativeCapabilities(fake)
	_, err := caller.Call(context.Background(), &largemodel.Request{
		Messages:       []schema.Message{schema.NewUserMessage(schema.ProtocolOpenAIChat, "hi")},
		ResponseSchema: map[string]any{"type": "object"},
	})
	fmt.Println(errors.Is(err, largemodel.ErrCapabilityUnavailable))
	fmt.Println(fake.Calls())
	// Output:
	// true
	// 0
}

// ExampleRequest_formalFields sets cross-provider sampling and tool_choice.
// Unset pointer fields stay off the wire; an explicit zero is sent.
func ExampleRequest_formalFields() {
	topP := 0.2
	req := &largemodel.Request{
		Model:      "gpt-4o",
		Messages:   []schema.Message{schema.NewUserMessage(schema.ProtocolOpenAIChat, "hi")},
		TopP:       &topP,
		ToolChoice: largemodel.ToolChoiceAutoValue(),
	}
	fmt.Println(*req.TopP)
	fmt.Println(req.ToolChoice.Mode)
	// Output:
	// 0.2
	// auto
}
