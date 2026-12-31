// Earth with a day map, city lights at night and a thin atmosphere.
// Positions on the unit sphere double as normals, in the planet's own frame.

struct Uniforms {
    mvp: mat4x4<f32>,
    model: mat4x4<f32>,
    sun: vec4<f32>,  // direction to the sun, planet frame
    eye: vec4<f32>,  // camera position, world frame
};

@group(0) @binding(0) var<uniform> u: Uniforms;
@group(0) @binding(1) var map_sampler: sampler;
@group(0) @binding(2) var day_map: texture_2d<f32>;
@group(0) @binding(3) var night_map: texture_2d<f32>;

struct VertexOutput {
    @builtin(position) clip: vec4<f32>,
    @location(0) normal: vec3<f32>,
    @location(1) world: vec3<f32>,
    @location(2) uv: vec2<f32>,
};

@vertex
fn vs_main(@location(0) position: vec3<f32>, @location(1) uv: vec2<f32>) -> VertexOutput {
    var out: VertexOutput;
    out.clip = u.mvp * vec4<f32>(position, 1.0);
    out.normal = position;
    out.world = (u.model * vec4<f32>(position, 1.0)).xyz;
    out.uv = uv;
    return out;
}

@fragment
fn fs_main(in: VertexOutput) -> @location(0) vec4<f32> {
    let day = textureSample(day_map, map_sampler, in.uv).rgb;
    let night = textureSample(night_map, map_sampler, in.uv).rgb;

    let height = dot(normalize(in.normal), u.sun.xyz); // sine of sun elevation
    let daylight = smoothstep(-0.10, 0.15, height);

    let lit = day * (0.25 + 0.95 * max(height, 0.0));
    // City lights: boost the bright parts of the night map over dim ground.
    let lights = night * night * vec3<f32>(2.2, 1.9, 1.4) + night * 0.25 + day * 0.04;
    var color = mix(lights, lit, daylight);

    // Atmosphere: blue rim where the surface is seen edge on.
    let facing = max(dot(normalize(in.world), normalize(u.eye.xyz - in.world)), 0.0);
    color += vec3<f32>(0.25, 0.5, 1.0) * pow(1.0 - facing, 3.0) * (0.12 + 0.6 * daylight);

    return vec4<f32>(color, 1.0);
}
