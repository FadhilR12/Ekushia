<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
</script>

<svelte:head><title>Ada masalah, admin Ekushia</title></svelte:head>

<div class="page-head enter">
	<div>
		<h1>{page.status === 404 ? 'Halaman tidak ditemukan' : 'Ada masalah'}</h1>
		<p class="lead">{page.error?.message ?? 'Coba muat ulang halaman ini.'}</p>
	</div>
</div>
<p class="aside-note"><a class="link" href={resolve('/')}>Kembali ke ringkasan</a></p>
