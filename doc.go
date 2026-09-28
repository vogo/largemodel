/*
 * Licensed to the Apache Software Foundation (ASF) under one or more
 * contributor license agreements.  See the NOTICE file distributed with
 * this work for additional information regarding copyright ownership.
 * The ASF licenses this file to You under the Apache License, Version 2.0
 * (the "License"); you may not use this file except in compliance with
 * the License.  You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

// Package largemodel is the module root and exports nothing. It is the
// single home for large-model access, in two layers that never reach into
// each other:
//
//   - [github.com/vogo/largemodel/schema] — the canonical, vendor-neutral
//     contract: Message, Event, Usage, ToolCall and the protocol tag that
//     records which wire shape a message was written in.
//   - [github.com/vogo/largemodel/openai] and
//     [github.com/vogo/largemodel/anthropic] — one complete, independent
//     client per protocol, plus [github.com/vogo/largemodel/model], which
//     turns those clients into a routed, governed Caller (middleware,
//     retry, failover, capability negotiation).
//
// The two layers answer different questions and keep different rules. The
// protocol packages stay lossless and vendor-native: a field is never dropped
// or renamed because another vendor lacks it. The schema and Caller layers are
// where a decision has to be made once for every vendor, and they reach
// vendor-native types only at the codec boundary — never in their own public
// API.
//
// The package clause survives so the module's architectural guard tests have a
// home; it declares no API of its own.
package largemodel
