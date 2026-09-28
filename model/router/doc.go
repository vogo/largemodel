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

// Package router is the protocol-neutral routing core for multi-backend model
// callers in largemodel: active endpoint selection, strategies, in-call retries,
// endpoint health, alias identity, observation and failure attribution.
//
// Application code should use [github.com/vogo/largemodel/model] instead of
// importing this package directly, unless building a custom routed backend.
//
// Protocol adapters live in [github.com/vogo/largemodel/model/provider/openais]
// and [github.com/vogo/largemodel/model/provider/anthropics].
package router
