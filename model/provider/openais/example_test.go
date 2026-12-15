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

package openais_test

import (
	"fmt"
	"log"

	largemodel "github.com/vogo/largemodel/model"
	"github.com/vogo/largemodel/model/provider/openais"
)

// ExampleWithExtraBody puts OpenAI-private fields in the openais namespace.
// Keys that collide with formal request fields are rejected here, not on the wire.
func ExampleWithExtraBody() {
	extra, err := openais.WithExtraBody(map[string]any{"enable_thinking": true})
	if err != nil {
		log.Fatal(err)
	}

	req := &largemodel.Request{
		Model:              "gpt-4o",
		ProviderExtensions: map[string]any{openais.ExtensionNamespace: extra},
	}
	_, exists := req.ProviderExtensions[openais.ExtensionNamespace]
	fmt.Println(exists)
	_, err = openais.WithExtraBody(map[string]any{"top_p": 0.1})
	fmt.Println(err != nil)
	// Output:
	// true
	// true
}
